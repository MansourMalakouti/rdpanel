package clientapi

import (
	"log/slog"
	"net/http"

	"github.com/bropines/rdpanel/internal/arinazammad"
)

// arinaQueue lists the open tickets of every company, so it is for panel
// administrators only: a device id and uuid are not enough.
func (h *handler) arinaQueue(w http.ResponseWriter, r *http.Request) {
	if !sessionFrom(r.Context()).user.IsAdmin() {
		writeError(w, http.StatusForbidden, "Administrators only")
		return
	}
	tickets, configured, err := arinazammad.Queue(r.Context())
	if err != nil {
		h.log.WarnContext(r.Context(), "arina ticket queue", slog.Any("err", err))
		writeError(w, http.StatusBadGateway, "Zammad is not reachable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"configured": configured, "data": tickets})
}
