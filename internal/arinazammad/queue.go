package arinazammad

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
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
	UpdatedAt time.Time `json:"updated_at"`
	StateID   int64     `json:"state_id"`
	URL       string    `json:"url"`
	// newest public message of the customer; -1 when it could not be read
	CustomerArticle int64 `json:"customer_article"`
}

const (
	queueFresh = 20 * time.Second // served without asking Zammad again
	queueStale = 10 * time.Minute // served while a new list is being read
)

// Reading every ticket takes many seconds, so one read at a time is shared by
// all callers and its result is kept.
var cache struct {
	sync.Mutex
	base    string
	tickets []QueueTicket
	err     error
	at      time.Time
	reading chan struct{} // closed when the running read ends
}

// Queue lists the open tickets, the longest waiting first. configured is false
// when Zammad is not set up. The list may be a little old.
func Queue(ctx context.Context) (tickets []QueueTicket, configured bool, err error) {
	base := strings.TrimRight(os.Getenv("ARINA_ZAMMAD_URL"), "/")
	if base == "" || os.Getenv("ARINA_ZAMMAD_TOKEN") == "" {
		return []QueueTicket{}, false, nil
	}
	cache.Lock()
	if cache.base != base {
		cache.base, cache.tickets, cache.err, cache.at, cache.reading = base, nil, nil, time.Time{}, nil
	}
	age := time.Since(cache.at)
	if cache.tickets != nil && age < queueFresh {
		defer cache.Unlock()
		return cache.tickets, true, nil
	}
	if cache.reading == nil {
		cache.reading = make(chan struct{})
		// not tied to this request: others wait for the same result
		go refresh(context.WithoutCancel(ctx), base, cache.reading)
	}
	done := cache.reading
	if cache.tickets != nil && age < queueStale {
		defer cache.Unlock()
		return cache.tickets, true, nil
	}
	cache.Unlock()
	select {
	case <-done:
	case <-ctx.Done():
		return nil, true, ctx.Err()
	}
	cache.Lock()
	defer cache.Unlock()
	if cache.err != nil {
		return nil, true, cache.err
	}
	return cache.tickets, true, nil
}

func refresh(ctx context.Context, base string, done chan struct{}) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	tickets, err := readOpen(ctx, base)
	cache.Lock()
	defer cache.Unlock()
	defer close(done)
	if cache.base != base {
		return
	}
	cache.err, cache.reading = err, nil
	if err == nil {
		cache.tickets, cache.at = tickets, time.Now()
	}
}

// closedStates returns the ids of the states that end a ticket. State names are
// translated by the administrator, so only the type of a state is reliable.
func closedStates(ctx context.Context, base string) (map[int64]bool, error) {
	var states []struct {
		ID   int64 `json:"id"`
		Type int64 `json:"state_type_id"`
	}
	if err := call(ctx, http.MethodGet, base+"/api/v1/ticket_states", nil, &states); err != nil {
		return nil, err
	}
	closed := map[int64]bool{}
	for _, s := range states {
		// Zammad's fixed types: 5 closed, 6 merged, 7 removed
		if s.Type >= 5 && s.Type <= 7 {
			closed[s.ID] = true
		}
	}
	return closed, nil
}

func readOpen(ctx context.Context, base string) ([]QueueTicket, error) {
	closed, err := closedStates(ctx, base)
	if err != nil {
		return nil, err
	}
	open := []QueueTicket{}
	// Zammad may return fewer than asked, so read until an empty page.
	for page := 1; page <= 200; page++ {
		var batch []QueueTicket
		url := fmt.Sprintf("%s/api/v1/tickets?expand=true&per_page=100&page=%d", base, page)
		if err := call(ctx, http.MethodGet, url, nil, &batch); err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			addCustomerArticles(ctx, base, open)
			slices.SortFunc(open, func(a, b QueueTicket) int { return a.CreatedAt.Compare(b.CreatedAt) })
			return open, nil
		}
		for _, t := range batch {
			if closed[t.StateID] {
				continue
			}
			t.DeviceID = FieldText(strings.ReplaceAll(string(t.DeviceID), " ", ""))
			t.URL = fmt.Sprintf("%s/#ticket/zoom/%d", base, t.ID)
			open = append(open, t)
		}
	}
	return nil, fmt.Errorf("too many tickets")
}

// Messages are read again only for tickets that changed since the last time.
// Only the single running refresh uses this map, but a changed address may
// start a second one.
var articles sync.Map // "base|ticket id" -> seenArticle

type seenArticle struct {
	updated time.Time
	id      int64
}

// addCustomerArticles is best effort: a failure never hides the queue. Zammad's
// last_contact_customer_at is not used, as web notes do not set it.
func addCustomerArticles(ctx context.Context, base string, tickets []QueueTicket) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	for i := range tickets {
		t := &tickets[i]
		key := fmt.Sprintf("%s|%d", base, t.ID)
		if v, ok := articles.Load(key); ok && v.(seenArticle).updated.Equal(t.UpdatedAt) {
			t.CustomerArticle = v.(seenArticle).id
			continue
		}
		var list []struct {
			ID       int64  `json:"id"`
			Sender   string `json:"sender"`
			Internal bool   `json:"internal"`
		}
		url := fmt.Sprintf("%s/api/v1/ticket_articles/by_ticket/%d?expand=true", base, t.ID)
		if err := call(ctx, http.MethodGet, url, nil, &list); err != nil {
			t.CustomerArticle = -1
			continue
		}
		for _, a := range list {
			if a.Sender == "Customer" && !a.Internal && a.ID > t.CustomerArticle {
				t.CustomerArticle = a.ID
			}
		}
		articles.Store(key, seenArticle{t.UpdatedAt, t.CustomerArticle})
	}
}
