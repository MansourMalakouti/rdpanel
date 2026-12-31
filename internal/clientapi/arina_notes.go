package clientapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/bropines/rdpanel/internal/arinazammad"
	"github.com/bropines/rdpanel/internal/store"
)

var arinaResults = map[string]string{"done": "حل شد", "follow_up": "نیاز به پیگیری", "onsite": "نیاز به مراجعه حضوری", "skipped": ""}

type arinaNoteRequest struct {
	ID      string `json:"id"`
	UUID    string `json:"uuid"`
	AuditID int64  `json:"audit_id"`
	Result  string `json:"result"`
	Body    string `json:"body"`
}

// arinaTechnician reads the request and proves the device by its uuid.
func (h *handler) arinaTechnician(w http.ResponseWriter, r *http.Request, req *arinaNoteRequest) bool {
	if err := decodeBody(w, r, req, maxBody); err != nil || !validID(req.ID) || req.UUID == "" {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return false
	}
	dev, err := h.st.Devices.GetByRustdeskID(r.Context(), req.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && dev.UUID != req.UUID) {
		writeError(w, http.StatusForbidden, "Unknown device")
		return false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return false
	}
	return true
}

// arinaPendingNote tells a technician's client which connection needs a note.
func (h *handler) arinaPendingNote(w http.ResponseWriter, r *http.Request) {
	var req arinaNoteRequest
	if !h.arinaTechnician(w, r, &req) {
		return
	}
	n, err := h.st.ArinaRatings.PendingNote(r.Context(), req.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusOK, map[string]any{})
	case err != nil:
		writeError(w, http.StatusInternalServerError, "Internal error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"audit_id": n.AuditID, "device": n.DeviceID,
			"host": n.Host, "company": n.Company, "seconds": n.Seconds})
	}
}

// arinaNote stores a note and copies it to the device's open ticket.
func (h *handler) arinaNote(w http.ResponseWriter, r *http.Request) {
	var req arinaNoteRequest
	if !h.arinaTechnician(w, r, &req) {
		return
	}
	label, known := arinaResults[req.Result]
	req.Body = strings.TrimSpace(req.Body)
	if !known || !utf8.ValidString(req.Body) || utf8.RuneCountInString(req.Body) > 2000 {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	device, err := h.st.ArinaRatings.AddNote(r.Context(), req.AuditID, req.ID, req.Result, req.Body)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "No session to note")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	ticket := ""
	if req.Result != "skipped" {
		// the note is already saved; Zammad being down only loses the copy
		ticket, err = arinazammad.AddNote(r.Context(), device, "نتیجه: "+label+"\n\n"+req.Body)
		if err == nil && ticket != "" {
			err = h.st.ArinaRatings.SetNoteTicket(r.Context(), req.AuditID, ticket)
		}
		if err != nil {
			slog.Warn("arina note not copied to zammad", "error", err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}
