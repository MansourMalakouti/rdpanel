package clientapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/bropines/rdpanel/internal/store"
)

type arinaCheck struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Level string `json:"level"`
}

// arinaHealth stores a device's health report, proven by its uuid.
func (h *handler) arinaHealth(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string       `json:"id"`
		UUID   string       `json:"uuid"`
		Host   string       `json:"host"`
		Checks []arinaCheck `json:"checks"`
	}
	if err := decodeBody(w, r, &req, maxBody); err != nil || !validID(req.ID) || req.UUID == "" ||
		len(req.Host) > maxField || len(req.Checks) == 0 || len(req.Checks) > 100 {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	dev, err := h.st.Devices.GetByRustdeskID(r.Context(), req.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && dev.UUID != req.UUID) {
		writeError(w, http.StatusForbidden, "Unknown device")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	report := store.ArinaDevice{DeviceID: req.ID, Host: req.Host}
	for _, c := range req.Checks {
		switch c.Level {
		case "warn":
			report.Warnings++
		case "bad":
			report.Problems++
		}
	}
	checks, err := json.Marshal(req.Checks)
	if err == nil {
		report.Checks = string(checks)
		err = h.st.ArinaRatings.SaveHealth(r.Context(), &report)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeEmpty(w)
}
