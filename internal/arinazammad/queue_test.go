package arinazammad

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQueueKeepsOpenTicketsOldestFirst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/ticket_states" {
			_, _ = w.Write([]byte(`[{"id":1,"state_type_id":1},{"id":2,"state_type_id":2},{"id":4,"state_type_id":5}]`))
			return
		}
		if r.URL.Path == "/api/v1/ticket_articles/by_ticket/1" {
			_, _ = w.Write([]byte(`[{"id":7,"sender":"Customer"},{"id":8,"sender":"Agent"},
				{"id":9,"sender":"Customer","internal":true}]`))
			return
		}
		if r.URL.Query().Get("page") != "1" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`[
			{"id":2,"state_id":2,"created_at":"2026-12-02T10:00:00Z","arinadesk":"12 34","organization":null},
			{"id":3,"state":"بسته شده","state_id":4,"created_at":"2026-12-01T09:00:00Z"},
			{"id":1,"state_id":1,"created_at":"2026-12-01T10:00:00Z","arinadesk":123456789,"phone":null}]`))
	}))
	defer srv.Close()
	t.Setenv("ARINA_ZAMMAD_URL", srv.URL+"/")
	t.Setenv("ARINA_ZAMMAD_TOKEN", "x")
	got, ok, err := Queue(context.Background())
	if err != nil || !ok || len(got) != 2 || got[0].ID != 1 || got[0].DeviceID != "123456789" || got[1].DeviceID != "1234" || got[0].CustomerArticle != 7 {
		t.Fatalf("%v %v %+v", ok, err, got)
	}
}
