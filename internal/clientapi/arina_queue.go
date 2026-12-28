package clientapi

import (
	"log/slog"
	"net/http"

	"github.com/bropines/rdpanel/internal/arinazammad"
)

// arinaQueue serves the technician's client. It shows the data of every
// company, so it is for panel administrators only: a device id and uuid are
// not enough. view=devices lists the customer devices, device=<id> is the
// dossier of one, and without either it lists the open tickets.
func (h *handler) arinaQueue(w http.ResponseWriter, r *http.Request) {
	if !sessionFrom(r.Context()).user.IsAdmin() {
		writeError(w, http.StatusForbidden, "Administrators only")
		return
	}
	q := r.URL.Query()
	if id := q.Get("device"); id != "" || q.Get("view") == "devices" {
		h.arinaCustomers(w, r, id)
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

func (h *handler) arinaCustomers(w http.ResponseWriter, r *http.Request, id string) {
	var data any
	var err error
	switch {
	case id == "":
		data, err = h.st.ArinaRatings.Customers(r.Context())
	case validID(id):
		data, err = h.st.ArinaRatings.Dossier(r.Context(), id)
	default:
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if err != nil {
		h.log.WarnContext(r.Context(), "arina customers", slog.Any("err", err))
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}
