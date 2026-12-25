// Package arinaupdate serves signed ArinaDesk releases: the update protocol of
// the client, the public download page and the admin upload. Releases are
// signed offline; the panel never holds the private key.
package arinaupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	metaName = "rustdesk-update.json"
	sigName  = "rustdesk-update.json.sig"
	pending  = "pending.upload"
	maxExe   = 200 << 20
)

var (
	releaseRe = regexp.MustCompile(`^v\d+\.\d+\.\d+(\+\d+)?$`)
	fileRe    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}\.exe$`)
)

type release struct {
	Version   string `json:"version"`
	ReleaseID string `json:"release_id"`
	Artifacts []struct {
		FileName string `json:"file_name"`
		Size     int64  `json:"size"`
		SHA256   string `json:"sha256"`
	} `json:"artifacts"`
}

func dir() string {
	if d := os.Getenv("ARINA_UPDATE_DIR"); d != "" {
		return d
	}
	return "/data/arina-update"
}

func current() (release, bool) {
	var rel release
	raw, err := os.ReadFile(filepath.Join(dir(), metaName))
	if err != nil || json.Unmarshal(raw, &rel) != nil || len(rel.Artifacts) != 1 ||
		!releaseRe.MatchString(rel.ReleaseID) || !fileRe.MatchString(rel.Artifacts[0].FileName) {
		return rel, false
	}
	return rel, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": "arina_update", "message": msg}})
}

// Latest answers the client's version check.
func Latest(w http.ResponseWriter, _ *http.Request) {
	url := ""
	if rel, ok := current(); ok {
		base := strings.TrimRight(os.Getenv("RDPANEL_PUBLIC_URL"), "/")
		url = base + "/rustdesk/rustdesk/releases/tag/" + rel.ReleaseID
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// File serves the signed metadata and the installer of the current release.
func File(releaseID, name string, w http.ResponseWriter, r *http.Request) {
	rel, ok := current()
	if !ok || releaseID != rel.ReleaseID ||
		(name != metaName && name != sigName && name != rel.Artifacts[0].FileName) {
		http.NotFound(w, r)
		return
	}
	serve(w, r, name)
}

func serve(w http.ResponseWriter, r *http.Request, name string) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30 * time.Minute))
	http.ServeFile(w, r, filepath.Join(dir(), name))
}

// Download serves the current installer under a stable address.
func Download(w http.ResponseWriter, r *http.Request) {
	rel, ok := current()
	if !ok {
		http.NotFound(w, r)
		return
	}
	name := rel.Artifacts[0].FileName
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-cache")
	serve(w, r, name)
}

// Page is the public download page.
func Page(w http.ResponseWriter, _ *http.Request) {
	body := `<p>فعلاً نسخه‌ای برای دانلود منتشر نشده است.</p>`
	if rel, ok := current(); ok {
		body = `<p>نسخه ` + html.EscapeString(rel.Version) + ` برای ویندوز ۶۴ بیتی</p>` +
			`<p><a href="/download/arinadesk.exe" style="display:inline-block;padding:14px 32px;border-radius:12px;` +
			`background:#1d6fe0;color:#fff;text-decoration:none">دانلود آرینادسک</a></p>` +
			`<p>پس از دانلود، فایل را اجرا و گزینه نصب را انتخاب کنید.</p>`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, `<!doctype html><html lang="fa" dir="rtl"><head><meta charset="utf-8">`+
		`<meta name="viewport" content="width=device-width,initial-scale=1"><title>دانلود آرینادسک</title></head>`+
		`<body style="font-family:Vazirmatn,Tahoma,sans-serif;text-align:center;padding:48px 16px">`+
		`<h1>پشتیبانی آرینت</h1>`+body+`</body></html>`)
}

// Status tells the admin page what is published.
func Status(w http.ResponseWriter, _ *http.Request) {
	rel, ok := current()
	writeJSON(w, http.StatusOK, map[string]any{"published": ok, "version": rel.Version})
}

// Upload stores the installer (raw body) until Publish accepts it.
func Upload(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(30 * time.Minute))
	err := os.MkdirAll(dir(), 0o750)
	var f *os.File
	if err == nil {
		f, err = os.Create(filepath.Join(dir(), pending))
	}
	if err == nil {
		_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, maxExe))
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "upload failed: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Publish checks the signed metadata against the uploaded installer and makes
// it the current release. The client verifies the signature itself.
func Publish(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Metadata  string `json:"metadata"`
		Signature string `json:"signature"`
	}
	var rel release
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req) != nil ||
		json.Unmarshal([]byte(req.Metadata), &rel) != nil || len(rel.Artifacts) != 1 ||
		!releaseRe.MatchString(rel.ReleaseID) || rel.ReleaseID != "v"+rel.Version ||
		!fileRe.MatchString(rel.Artifacts[0].FileName) || !json.Valid([]byte(req.Signature)) {
		fail(w, http.StatusBadRequest, "invalid metadata or signature file")
		return
	}
	a := rel.Artifacts[0]
	upload := filepath.Join(dir(), pending)
	sum, size, err := hashFile(upload)
	if err != nil || sum != a.SHA256 || size != a.Size {
		fail(w, http.StatusBadRequest, "the installer does not match the signed metadata")
		return
	}
	old, had := current()
	err = os.Rename(upload, filepath.Join(dir(), a.FileName))
	if err == nil {
		err = os.WriteFile(filepath.Join(dir(), sigName), []byte(req.Signature), 0o640)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(dir(), metaName), []byte(req.Metadata), 0o640)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "publish failed: "+err.Error())
		return
	}
	if had && old.Artifacts[0].FileName != a.FileName {
		_ = os.Remove(filepath.Join(dir(), old.Artifacts[0].FileName))
	}
	w.WriteHeader(http.StatusNoContent)
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, err
}
