package adminapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/bropines/rdpanel/internal/arinazammad"
	"github.com/bropines/rdpanel/internal/httpx"
)

type arinaTicket struct {
	Number    string     `json:"number"`
	Title     string     `json:"title"`
	State     string     `json:"state"`
	CreatedAt time.Time  `json:"created_at"`
	ClosedAt  *time.Time `json:"close_at"`
	// used for matching only
	Organization string                `json:"organization,omitempty"`
	DeviceID     arinazammad.FieldText `json:"arinadesk,omitempty"`
}

// handleArinaTickets lists the Zammad tickets a company opened in [from, to).
// A ticket belongs to the company when its arinadesk field is one of the
// group's devices, or its organization has the group's name.
func (c *b2bCore) handleArinaTickets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	company := q.Get("company")
	from, errFrom := time.Parse(time.RFC3339, q.Get("from"))
	to, errTo := time.Parse(time.RFC3339, q.Get("to"))
	if company == "" || errFrom != nil || errTo != nil {
		badRequest(w, "company, from and to are required")
		return
	}
	base, token := strings.TrimRight(os.Getenv("ARINA_ZAMMAD_URL"), "/"), os.Getenv("ARINA_ZAMMAD_TOKEN")
	if base == "" || token == "" {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"configured": false, "data": []arinaTicket{}})
		return
	}
	ids, err := c.d.Store.ArinaRatings.GroupDevices(r.Context(), company)
	if err != nil {
		c.fail(w, r, "company devices", err)
		return
	}
	all, err := zammadTickets(r.Context(), base, token)
	if err != nil {
		c.fail(w, r, "zammad tickets", err)
		return
	}
	out := []arinaTicket{}
	for _, t := range all {
		mine := ids[strings.ReplaceAll(string(t.DeviceID), " ", "")] || strings.EqualFold(t.Organization, company)
		if mine && !t.CreatedAt.Before(from) && t.CreatedAt.Before(to) {
			t.Organization, t.DeviceID = "", ""
			out = append(out, t)
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"configured": true, "data": out})
}

func zammadTickets(ctx context.Context, base, token string) ([]arinaTicket, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	var all []arinaTicket
	// Zammad may return fewer than asked, so read until an empty page.
	for page := 1; page <= 200; page++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			fmt.Sprintf("%s/api/v1/tickets?expand=true&per_page=100&page=%d", base, page), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Token token="+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		var batch []arinaTicket
		if res.StatusCode == http.StatusOK {
			err = json.NewDecoder(res.Body).Decode(&batch)
		} else {
			err = fmt.Errorf("zammad answered %d", res.StatusCode)
		}
		_ = res.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			return all, nil
		}
		all = append(all, batch...)
	}
	return nil, fmt.Errorf("too many tickets")
}
