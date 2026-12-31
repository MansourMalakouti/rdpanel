package clientapi

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bropines/rdpanel/internal/store"
)

// A handover passes a running support session to a colleague. It lives for two
// minutes in memory; the customer's device makes the one-time password.
const arinaHandoverTTL = 2 * time.Minute

type arinaHandover struct {
	ID       int64  `json:"id"`
	Device   string `json:"device"`
	Host     string `json:"host"`
	Company  string `json:"company"`
	Note     string `json:"note"`
	From     string `json:"from"`
	Status   string `json:"status"` // pending, accepted, declined
	Password string `json:"password,omitempty"`
	fromID   int64
	toID     int64
	until    time.Time
}

var arinaHandovers struct {
	sync.Mutex
	last int64
	list []*arinaHandover
	// safe holds the devices asked to restart in Safe Mode, until when.
	safe map[string]time.Time
}

// liveHandovers drops the expired ones. The caller holds the lock.
func liveHandovers() []*arinaHandover {
	now := time.Now()
	arinaHandovers.list = slices.DeleteFunc(arinaHandovers.list,
		func(x *arinaHandover) bool { return now.After(x.until) })
	return arinaHandovers.list
}

func arinaName(u *store.User) string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

// arinaTeam serves colleagues, devices in session and the caller's handovers.
func (h *handler) arinaTeam(w http.ResponseWriter, r *http.Request) {
	me := sessionFrom(r.Context()).user
	users, _, err := h.st.Users.List(r.Context(), store.ListUsersParams{Status: store.UserActive, Limit: 200})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	devices, err := h.st.ArinaRatings.Customers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	colleagues := []map[string]any{}
	for _, u := range users {
		if u.ID != me.ID && u.IsAdmin() {
			colleagues = append(colleagues, map[string]any{"id": u.ID, "name": arinaName(u)})
		}
	}
	busy := []store.ArinaCustomer{}
	for _, d := range devices {
		if d.Technician != "" {
			busy = append(busy, d)
		}
	}
	incoming := []arinaHandover{}
	outgoing := []arinaHandover{}
	arinaHandovers.Lock()
	for _, x := range liveHandovers() {
		if x.toID == me.ID {
			incoming = append(incoming, *x)
		}
		if x.fromID == me.ID {
			c := *x
			c.Password = "" // only the receiver gets it
			outgoing = append(outgoing, c)
		}
	}
	arinaHandovers.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"colleagues": colleagues, "busy": busy, "incoming": incoming, "outgoing": outgoing}})
}

// arinaHandoverAction starts, accepts or declines a handover, or asks the
// device of a running session to restart in Safe Mode.
func (h *handler) arinaHandoverAction(w http.ResponseWriter, r *http.Request, action, device, note string, to, id int64) {
	me := sessionFrom(r.Context()).user
	if action != "start" && action != "safemode" {
		var done *arinaHandover
		arinaHandovers.Lock()
		for _, x := range liveHandovers() {
			if x.ID == id && x.toID == me.ID && x.Status == "pending" {
				x.Status = "declined"
				if action == "accept" {
					x.Status = "accepted"
				}
				x.until = time.Now().Add(arinaHandoverTTL)
				c := *x
				done = &c
			}
		}
		arinaHandovers.Unlock()
		if done == nil {
			writeError(w, http.StatusNotFound, "Handover expired")
			return
		}
		if done.Status == "accepted" {
			h.arinaLogHandover(r, done, arinaName(me))
		}
		writeEmpty(w)
		return
	}
	devices, err := h.st.ArinaRatings.Customers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	// only a running session can be passed on: the customer has let us in
	i := slices.IndexFunc(devices, func(d store.ArinaCustomer) bool { return d.DeviceID == device && d.Technician != "" })
	if action == "safemode" {
		if i < 0 {
			writeError(w, http.StatusBadRequest, "No running session")
			return
		}
		arinaHandovers.Lock()
		if arinaHandovers.safe == nil {
			arinaHandovers.safe = map[string]time.Time{}
		}
		arinaHandovers.safe[device] = time.Now().Add(time.Minute)
		arinaHandovers.Unlock()
		h.log.InfoContext(r.Context(), "arina safe mode restart asked", "device", device, "by", me.Username)
		writeEmpty(w)
		return
	}
	colleague, err := h.st.Users.GetByID(r.Context(), to)
	if i < 0 || err != nil || !colleague.IsAdmin() || !colleague.IsActive() {
		writeError(w, http.StatusBadRequest, "No running session or unknown colleague")
		return
	}
	arinaHandovers.Lock()
	liveHandovers()
	arinaHandovers.last++
	arinaHandovers.list = append(arinaHandovers.list, &arinaHandover{
		ID: arinaHandovers.last, Device: device, Host: devices[i].Host, Company: devices[i].Company,
		Note: strings.TrimSpace(note), From: arinaName(me), Status: "pending",
		fromID: me.ID, toID: to, until: time.Now().Add(arinaHandoverTTL),
	})
	arinaHandovers.Unlock()
	writeEmpty(w)
}

// arinaLogHandover puts the handover on top of the device's pinned note.
func (h *handler) arinaLogHandover(r *http.Request, x *arinaHandover, to string) {
	line := time.Now().Format("2006-01-02 15:04") + " — تحویل از " + x.From + " به " + to
	if x.Note != "" {
		line += ": " + x.Note
	}
	text := []rune(strings.TrimSpace(line + "\n" + h.arinaDeviceNote(r.Context(), x.Device)))
	if len(text) > 2000 {
		text = text[:2000]
	}
	me := sessionFrom(r.Context()).user
	if err := h.st.Settings.Set(r.Context(), arinaNoteKey+x.Device, string(text), &me.ID); err != nil {
		h.log.WarnContext(r.Context(), "arina handover note", "err", err)
	}
}

// arinaDeviceHandover answers the customer's device: whether a colleague is
// waiting or a Safe Mode restart was asked for. With a password it hands that
// password to the colleague.
func arinaDeviceHandover(w http.ResponseWriter, device, password string) {
	wanted := false
	arinaHandovers.Lock()
	for _, x := range liveHandovers() {
		if x.Device == device && x.Status == "accepted" && x.Password == "" {
			wanted = true
			if password != "" {
				x.Password = password
			}
		}
	}
	// handed out once, to the device's own poll
	safe := password == "" && time.Now().Before(arinaHandovers.safe[device])
	if safe {
		delete(arinaHandovers.safe, device)
	}
	arinaHandovers.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"wanted": wanted, "safemode": safe})
}
