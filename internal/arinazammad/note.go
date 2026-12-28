// Package arinazammad copies session notes into Zammad.
package arinazammad

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type ticket struct {
	ID        int64     `json:"id"`
	Number    string    `json:"number"`
	State     string    `json:"state"`
	DeviceID  FieldText `json:"arinadesk"`
	UpdatedAt time.Time `json:"updated_at"`
}

func call(ctx context.Context, method, url string, body, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, url, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Token token="+os.Getenv("ARINA_ZAMMAD_TOKEN"))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("zammad answered %d", res.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// AddNote adds an internal note to the most recently updated open ticket of the
// device. It returns the ticket number, empty when there is no such ticket or
// Zammad is not configured.
func AddNote(ctx context.Context, deviceID, text string) (string, error) {
	base := strings.TrimRight(os.Getenv("ARINA_ZAMMAD_URL"), "/")
	if base == "" || os.Getenv("ARINA_ZAMMAD_TOKEN") == "" {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var best ticket
	for page := 1; page <= 200; page++ {
		var batch []ticket
		url := fmt.Sprintf("%s/api/v1/tickets?expand=true&per_page=100&page=%d", base, page)
		if err := call(ctx, http.MethodGet, url, nil, &batch); err != nil {
			return "", err
		}
		if len(batch) == 0 {
			break
		}
		for _, t := range batch {
			open := t.State != "closed" && t.State != "merged"
			if open && strings.ReplaceAll(string(t.DeviceID), " ", "") == deviceID && t.UpdatedAt.After(best.UpdatedAt) {
				best = t
			}
		}
	}
	if best.ID == 0 {
		return "", nil
	}
	err := call(ctx, http.MethodPost, base+"/api/v1/ticket_articles", map[string]any{
		"ticket_id": best.ID, "subject": "یادداشت پشتیبانی راه دور", "body": text,
		"content_type": "text/plain", "type": "note", "internal": true,
	}, nil)
	if err != nil {
		return "", err
	}
	return best.Number, nil
}
