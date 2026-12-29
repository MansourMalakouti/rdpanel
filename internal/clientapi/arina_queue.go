package clientapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/bropines/rdpanel/internal/arinazammad"
	"github.com/bropines/rdpanel/internal/store"
)

// arinaNoteKey prefixes the setting that holds a device's pinned note.
const arinaNoteKey = "arina.device_note."

type arinaDossier struct {
	*store.ArinaDossier
	Note    string                    `json:"note"`
	Tickets []arinazammad.QueueTicket `json:"tickets"`
}

func (h *handler) arinaDeviceNote(ctx context.Context, id string) string {
	var note string
	if err := h.st.Settings.Get(ctx, arinaNoteKey+id, &note); err != nil {
		return ""
	}
	return note
}

// arinaDeviceTickets lists the open tickets of a device. The dossier is still
// useful without them, so a slow or failing Zammad leaves the list empty.
func arinaDeviceTickets(ctx context.Context, id string) []arinazammad.QueueTicket {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out := []arinazammad.QueueTicket{}
	all, _, err := arinazammad.Queue(ctx)
	if err != nil {
		return out
	}
	for _, t := range all {
		if string(t.DeviceID) == id {
			out = append(out, t)
		}
	}
	return out
}

// arinaSaveNote stores the pinned note of a device, for administrators only.
func (h *handler) arinaSaveNote(w http.ResponseWriter, r *http.Request) {
	user := sessionFrom(r.Context()).user
	if !user.IsAdmin() {
		writeError(w, http.StatusForbidden, "Administrators only")
		return
	}
	var req struct {
		Device string `json:"device"`
		Note   string `json:"note"`
		Action string `json:"action"`
		To     int64  `json:"to"`
		ID     int64  `json:"id"`
	}
	if err := decodeBody(w, r, &req, maxBody); err != nil || (req.Action == "" && !validID(req.Device)) ||
		utf8.RuneCountInString(req.Note) > 2000 {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if req.Action != "" {
		h.arinaHandoverAction(w, r, req.Action, req.Device, req.Note, req.To, req.ID)
		return
	}
	if err := h.st.Settings.Set(r.Context(), arinaNoteKey+req.Device, req.Note, &user.ID); err != nil {
		h.log.WarnContext(r.Context(), "arina device note", slog.Any("err", err))
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeEmpty(w)
}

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
	if q.Get("view") == "team" {
		h.arinaTeam(w, r)
		return
	}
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
		var d *store.ArinaDossier
		if d, err = h.st.ArinaRatings.Dossier(r.Context(), id); err == nil {
			data = arinaDossier{ArinaDossier: d, Note: h.arinaDeviceNote(r.Context(), id),
				Tickets: arinaDeviceTickets(r.Context(), id)}
		}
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
