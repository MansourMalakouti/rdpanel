package clientapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/bropines/rdpanel/internal/store"
)

// arinaAccess records or revokes a customer's grant, proven by the uuid.
func (h *handler) arinaAccess(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string `json:"id"`
		UUID     string `json:"uuid"`
		Password string `json:"password"`
		Seconds  int    `json:"seconds"`
		Handover bool   `json:"handover"`
	}
	if err := decodeBody(w, r, &req, maxBody); err != nil || !validID(req.ID) || req.UUID == "" ||
		req.Seconds < 0 || req.Seconds > 8*3600 || len(req.Password) > 64 ||
		(req.Seconds > 0 && len(req.Password) < 8) {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	dev, err := h.st.Devices.GetByRustdeskID(r.Context(), req.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && dev.UUID != req.UUID) {
		writeError(w, http.StatusForbidden, "Unknown device")
		return
	}
	if err == nil && req.Handover {
		if req.Password != "" && len(req.Password) < 8 {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}
		arinaDeviceHandover(w, req.ID, req.Password)
		return
	}
	if err == nil {
		err = h.st.ArinaRatings.Grant(r.Context(), req.ID, req.Password, time.Duration(req.Seconds)*time.Second)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeEmpty(w)
}
