package arinazammad

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// FieldText reads a custom field that Zammad sends as text, a number or null,
// depending on how the field was created.
type FieldText string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FieldText) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*f = FieldText(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = FieldText(n)
	return nil
}

// QueueTicket is an open ticket as a technician sees it.
type QueueTicket struct {
	ID        int64     `json:"id"`
	Number    string    `json:"number"`
	Title     string    `json:"title"`
	State     string    `json:"state"`
	Company   string    `json:"organization"`
	Requester FieldText `json:"name"`
	Phone     FieldText `json:"phone"`
	DeviceID  FieldText `json:"arinadesk"`
	CreatedAt time.Time `json:"created_at"`
	URL       string    `json:"url"`
}

// Queue lists the open tickets, the longest waiting first. configured is false
// when Zammad is not set up.
func Queue(ctx context.Context) (tickets []QueueTicket, configured bool, err error) {
	base := strings.TrimRight(os.Getenv("ARINA_ZAMMAD_URL"), "/")
	if base == "" || os.Getenv("ARINA_ZAMMAD_TOKEN") == "" {
		return []QueueTicket{}, false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	open := []QueueTicket{}
	// Zammad may return fewer than asked, so read until an empty page.
	for page := 1; page <= 200; page++ {
		var batch []QueueTicket
		url := fmt.Sprintf("%s/api/v1/tickets?expand=true&per_page=100&page=%d", base, page)
		if err := call(ctx, http.MethodGet, url, nil, &batch); err != nil {
			return nil, true, err
		}
		if len(batch) == 0 {
			slices.SortFunc(open, func(a, b QueueTicket) int { return a.CreatedAt.Compare(b.CreatedAt) })
			return open, true, nil
		}
		for _, t := range batch {
			if t.State == "closed" || t.State == "merged" {
				continue
			}
			t.DeviceID = FieldText(strings.ReplaceAll(string(t.DeviceID), " ", ""))
			t.URL = fmt.Sprintf("%s/#ticket/zoom/%d", base, t.ID)
			open = append(open, t)
		}
	}
	return nil, true, fmt.Errorf("too many tickets")
}
