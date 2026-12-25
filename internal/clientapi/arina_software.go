package clientapi

import (
	"errors"
	"net/http"

	"github.com/bropines/rdpanel/internal/store"
)

// arinaSoftware stores a device's installed programs, proven by its uuid.
func (h *handler) arinaSoftware(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string           `json:"id"`
		UUID  string           `json:"uuid"`
		Host  string           `json:"host"`
		OS    string           `json:"os"`
		Items []store.ArinaApp `json:"items"`
	}
	if err := decodeBody(w, r, &req, maxBody); err != nil || !validID(req.ID) || req.UUID == "" ||
		len(req.Host) > maxField || len(req.OS) > maxField || len(req.Items) == 0 || len(req.Items) > 2000 {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	dev, err := h.st.Devices.GetByRustdeskID(r.Context(), req.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && dev.UUID != req.UUID) {
		writeError(w, http.StatusForbidden, "Unknown device")
		return
	}
	if err == nil {
		err = h.st.ArinaRatings.SaveSoftware(r.Context(),
			&store.ArinaSoftware{DeviceID: req.ID, Host: req.Host, OS: req.OS, Items: req.Items})
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeEmpty(w)
}
