// Package arinaupdate serves signed ArinaDesk releases: the update protocol of
// the client, the public download page and the admin upload. Releases are
// signed offline; the panel never holds the private key.
package arinaupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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
	Notes     string `json:"notes,omitempty"`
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

// arinaFeatures is the fixed feature list shown on the download page.
var arinaFeatures = []struct{ Icon, Title, Body string }{
	{"🔒", "اتصال رمزنگاری‌شده", "ارتباط بین دستگاه شما و کارشناس آرینت سرتاسر رمزنگاری می‌شود."},
	{"🪪", "دسترسی با اجازه شما", "هر اتصال را خودتان تأیید می‌کنید، یا برای مدت مشخصی اجازه می‌دهید."},
	{"🩺", "پایش سلامت سیستم", "وضعیت دیسک، شبکه و نرم‌افزارها پیش از بروز مشکل دیده می‌شود."},
	{"🔄", "به‌روزرسانی خودکار", "نسخه‌های جدید بدون نیاز به کاری از سمت شما نصب می‌شوند."},
	{"🎫", "ثبت یک‌کلیکی تیکت", "درخواست پشتیبانی را مستقیم از همین برنامه ارسال کنید."},
	{"🇮🇷", "رابط کاملاً فارسی", "ساخته‌شده برای کاربر فارسی‌زبان، راست‌چین و روان."},
}

// Page is the public download page.
func Page(w http.ResponseWriter, _ *http.Request) {
	rel, ok := current()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, arinaDownloadHTML(rel, ok))
}

func arinaDownloadHTML(rel release, ok bool) string {
	var hero, notes string
	if ok {
		hero = `<p class="eyebrow">نسخه ` + html.EscapeString(rel.Version) + ` · ویندوز ۶۴ بیتی</p>` +
			`<h1>آرینادسک</h1>` +
			`<p class="lead">ابزار پشتیبانی از راه دور آرینت — سریع، امن و کاملاً فارسی.</p>` +
			`<a class="cta" href="/download/arinadesk.exe"><span class="cta-icon">⬇</span>دانلود آرینادسک</a>` +
			`<p class="hint">پس از دانلود، فایل را اجرا و گزینه نصب را انتخاب کنید.</p>`
		if strings.TrimSpace(rel.Notes) != "" {
			var items strings.Builder
			for _, line := range strings.Split(rel.Notes, "\n") {
				line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-"))
				if line != "" {
					items.WriteString("<li>" + html.EscapeString(strings.TrimSpace(line)) + "</li>")
				}
			}
			if items.Len() > 0 {
				notes = `<section class="panel reveal"><h2>تغییرات این نسخه</h2><ul class="changelog">` +
					items.String() + `</ul></section>`
			}
		}
	} else {
		hero = `<p class="eyebrow">آرینادسک</p>` +
			`<h1>به‌زودی</h1>` +
			`<p class="lead">نسخه‌ای برای دانلود هنوز منتشر نشده است.</p>`
	}

	accents := [...]string{"var(--brand)", "var(--accent-3)", "var(--brand-2)"}
	var features strings.Builder
	for i, f := range arinaFeatures {
		features.WriteString(fmt.Sprintf(
			`<div class="card reveal" style="--d:%dms"><div class="card-icon" style="--c:%s">%s</div>`+
				`<h3>%s</h3><p>%s</p></div>`,
			i*80, accents[i%len(accents)], f.Icon, html.EscapeString(f.Title), html.EscapeString(f.Body)))
	}

	return `<!doctype html><html lang="fa" dir="rtl"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<title>دانلود آرینادسک — پشتیبانی آرینت</title><style>` + arinaDownloadCSS + `</style></head><body>` +
		`<div class="blob blob-a"></div><div class="blob blob-b"></div><div class="blob blob-c"></div>` +
		`<main>` +
		`<div class="brand reveal">آرینت</div>` +
		`<section class="hero reveal">` + hero + `</section>` +
		`<section class="grid">` + features.String() + `</section>` +
		notes +
		`<footer class="reveal">پشتیبانی آرینت · ساخته‌شده بر پایه RustDesk</footer>` +
		`</main>` +
		`<script src="/download/app.js" defer></script>` +
		`</body></html>`
}

// AppJS serves the download page's small reveal-on-scroll script as a regular
// same-origin file, so it runs under a strict script-src 'self' CSP (no
// inline <script>, no nonce needed).
func AppJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = io.WriteString(w, arinaDownloadJS)
}

const arinaDownloadCSS = `
@font-face{font-family:Vazirmatn;font-weight:400;font-style:normal;font-display:swap;
  src:url("/download/fonts/Vazirmatn-Regular.woff2") format("woff2")}
@font-face{font-family:Vazirmatn;font-weight:500;font-style:normal;font-display:swap;
  src:url("/download/fonts/Vazirmatn-Medium.woff2") format("woff2")}
@font-face{font-family:Vazirmatn;font-weight:600;font-style:normal;font-display:swap;
  src:url("/download/fonts/Vazirmatn-SemiBold.woff2") format("woff2")}
@font-face{font-family:Vazirmatn;font-weight:700;font-style:normal;font-display:swap;
  src:url("/download/fonts/Vazirmatn-Bold.woff2") format("woff2")}
@font-face{font-family:Vazirmatn;font-weight:800;font-style:normal;font-display:swap;
  src:url("/download/fonts/Vazirmatn-ExtraBold.woff2") format("woff2")}
:root{--bg:#eef1f9;--bg-2:#e4e9f7;--surface:#ffffff;--text:#13161f;--muted:#5b6472;--line:#e3e8f2;
  --brand:#2f6fed;--brand-2:#13c2a4;--accent-3:#a855f7;--shadow:0 24px 56px -22px rgba(21,24,31,.28);
  color-scheme:light dark}
@media (prefers-color-scheme:dark){:root{--bg:#0a0e16;--bg-2:#0d1420;--surface:#151b27;--text:#f1f4fa;
  --muted:#99a3b5;--line:#232c3d;--shadow:0 24px 56px -20px rgba(0,0,0,.7)}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;background:linear-gradient(180deg,var(--bg),var(--bg-2) 60%);color:var(--text);
  font-family:Vazirmatn,Tahoma,"Segoe UI",sans-serif;overflow-x:hidden;position:relative}
main{position:relative;z-index:1;max-width:900px;margin:0 auto;padding:56px 20px 48px}
.blob{position:fixed;border-radius:50%;filter:blur(70px);z-index:0;animation:float 15s ease-in-out infinite}
.blob-a{width:480px;height:480px;background:radial-gradient(circle,var(--brand),transparent 70%);
  opacity:.55;top:-160px;right:-140px}
.blob-b{width:420px;height:420px;background:radial-gradient(circle,var(--brand-2),transparent 70%);
  opacity:.5;bottom:-160px;left:-120px;animation-delay:-7s}
.blob-c{width:320px;height:320px;background:radial-gradient(circle,var(--accent-3),transparent 70%);
  opacity:.35;top:40%;left:50%;animation-delay:-3s}
@keyframes float{0%,100%{transform:translate(0,0) scale(1)}50%{transform:translate(-26px,30px) scale(1.1)}}
.brand{text-align:center;font-weight:700;letter-spacing:.06em;color:var(--muted);margin-bottom:32px;
  text-transform:uppercase;font-size:13px}
.hero{text-align:center;padding:24px 16px 8px}
.eyebrow{display:inline-flex;align-items:center;gap:6px;padding:6px 16px;border-radius:999px;
  background:color-mix(in srgb,var(--brand) 14%,var(--surface));border:1px solid color-mix(in srgb,var(--brand) 30%,transparent);
  color:var(--brand);font-size:13px;font-weight:600;margin:0 0 18px}
h1{font-size:clamp(34px,7vw,52px);margin:0 0 14px;font-weight:800;line-height:1.15;color:var(--brand)}
@supports ((-webkit-background-clip:text) or (background-clip:text)){
h1{background:linear-gradient(90deg,var(--brand),var(--accent-3) 55%,var(--brand-2));
  -webkit-background-clip:text;background-clip:text;-webkit-text-fill-color:transparent;color:transparent}}
.lead{color:var(--muted);font-size:17.5px;max-width:480px;margin:0 auto 30px;line-height:1.9;font-weight:500}
.cta{display:inline-flex;align-items:center;gap:10px;padding:17px 38px;border-radius:16px;
  background:linear-gradient(135deg,var(--brand),var(--accent-3) 60%,var(--brand-2));color:#fff;
  text-decoration:none;font-weight:700;font-size:17.5px;box-shadow:0 20px 44px -16px color-mix(in srgb,var(--brand) 60%,transparent);
  transition:transform .25s,box-shadow .25s;animation:pulse 2.4s ease-in-out infinite}
.cta:hover{transform:translateY(-3px) scale(1.03)}
.cta-icon{font-size:20px;animation:bounce 1.7s ease-in-out infinite}
@keyframes pulse{0%,100%{box-shadow:0 20px 44px -16px color-mix(in srgb,var(--brand) 55%,transparent)}
  50%{box-shadow:0 26px 60px -14px color-mix(in srgb,var(--brand) 75%,transparent)}}
@keyframes bounce{0%,100%{transform:translateY(0)}50%{transform:translateY(3px)}}
.hint{color:var(--muted);font-size:13px;margin-top:20px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:18px;margin-top:52px}
.card{background:var(--surface);border:1px solid var(--line);border-radius:20px;padding:24px;
  box-shadow:var(--shadow);transition:transform .25s,box-shadow .25s}
.card:hover{transform:translateY(-4px)}
.card-icon{width:48px;height:48px;border-radius:14px;display:flex;align-items:center;justify-content:center;
  font-size:22px;margin-bottom:14px;background:color-mix(in srgb,var(--c,var(--brand)) 16%,var(--surface))}
.card h3{margin:0 0 6px;font-size:16px;font-weight:700}
.card p{margin:0;color:var(--muted);font-size:13.5px;line-height:1.8}
.panel{background:var(--surface);border:1px solid var(--line);border-radius:20px;padding:28px 26px;
  margin-top:32px;box-shadow:var(--shadow)}
.panel h2{margin:0 0 16px;font-size:18px;font-weight:700}
.changelog{margin:0;padding-inline-start:0;list-style:none;color:var(--text);font-size:14.5px;line-height:1.9}
.changelog li{position:relative;padding-inline-start:22px;margin-bottom:10px}
.changelog li::before{content:"";position:absolute;inline-size:8px;block-size:8px;border-radius:50%;
  top:7px;inset-inline-start:0;background:linear-gradient(135deg,var(--brand),var(--brand-2))}
footer{text-align:center;color:var(--muted);font-size:12.5px;margin-top:52px}
.reveal{opacity:0;transform:translateY(16px);transition:opacity .6s ease,transform .6s ease}
.reveal.in{opacity:1;transform:none}
.grid .card.reveal{transition-delay:var(--d)}
`

const arinaDownloadJS = `
var els = document.querySelectorAll(".reveal");
if (!("IntersectionObserver" in window)) {
  els.forEach(function (e) { e.classList.add("in"); });
} else {
  var io = new IntersectionObserver(function (entries) {
    entries.forEach(function (en) {
      if (en.isIntersecting) { en.target.classList.add("in"); io.unobserve(en.target); }
    });
  }, { threshold: 0.12 });
  els.forEach(function (e) { io.observe(e); });
}
`

// Status tells the admin page what is published.
func Status(w http.ResponseWriter, _ *http.Request) {
	rel, ok := current()
	writeJSON(w, http.StatusOK, map[string]any{"published": ok, "version": rel.Version, "notes": rel.Notes})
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
