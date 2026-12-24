package clientapi

import (
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/bropines/rdpanel/internal/store"
)

// A little under the client's two minutes: the two clocks start separately.
const arinaMinSession = 110 * time.Second

type arinaRatingRequest struct {
	ID      string `json:"id"`
	UUID    string `json:"uuid"`
	Peer    string `json:"peer"`
	Stars   int    `json:"stars"`
	Reasons string `json:"reasons"`
	Comment string `json:"comment"`
}

// arinaRating stores a customer's rating. The device proves itself with the
// uuid it registered through sysinfo.
func (h *handler) arinaRating(w http.ResponseWriter, r *http.Request) {
	var req arinaRatingRequest
	if err := decodeBody(w, r, &req, maxBody); err != nil || !validID(req.ID) || req.UUID == "" ||
		req.Stars < 1 || req.Stars > 5 || len(req.Reasons) > maxField || len(req.Comment) > maxField ||
		!utf8.ValidString(req.Reasons+req.Comment) {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	d, err := h.st.Devices.GetByRustdeskID(r.Context(), req.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && d.UUID != req.UUID) {
		writeError(w, http.StatusForbidden, "Unknown device")
		return
	}
	if err == nil {
		err = h.st.ArinaRatings.Rate(r.Context(), req.ID, req.Peer, arinaMinSession,
			req.Stars, req.Reasons, req.Comment)
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "No session to rate")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "Internal error")
	default:
		writeEmpty(w)
	}
}
