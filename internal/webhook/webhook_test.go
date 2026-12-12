package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bropines/rdpanel/internal/events"
)

func TestWebhookDispatch(t *testing.T) {
	var (
		mu       sync.Mutex
		received []Payload
		headers  []http.Header
	)

	secret := "super-secret"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var p Payload
		_ = json.Unmarshal(body, &p)
		mu.Lock()
		received = append(received, p)
		headers = append(headers, r.Header.Clone())
		mu.Unlock()

		// Verify the signature the way a receiver would: HMAC over
		// "<timestamp>.<body>".
		ts := r.Header.Get("X-RDPanel-Timestamp")
		if ts != "1792152000" {
			t.Errorf("timestamp header %q", ts)
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(ts + "."))
		mac.Write(body)
		wantSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		if got := r.Header.Get("X-Signature-256"); got != wantSig {
			t.Errorf("got sig %s, want %s", got, wantSig)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	bus := events.NewBus(nil)
	svc := New(Config{
		URL:    srv.URL,
		Secret: secret,
		Bus:    bus,
		Now:    func() time.Time { return time.Unix(1792152000, 0) },
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go svc.Run(ctx)

	// Wait for subscription to register
	for bus.Subscribers() == 0 {
		time.Sleep(10 * time.Millisecond)
	}

	// Publish an active relay event (should be filtered out)
	bus.Publish(events.RelayHealth, events.RelayState{
		ID:     1,
		Name:   "relay-1",
		Health: "active",
	}, events.Admins)

	// Publish an offline relay event (should be sent)
	bus.Publish(events.RelayHealth, events.RelayState{
		ID:     2,
		Name:   "relay-2",
		Health: "offline",
		Error:  "connection refused",
	}, events.Admins)

	// Publish HBBS up event (should be filtered out)
	bus.Publish(events.HBBSHealth, events.Health{
		Component: "hbbs",
		Up:        true,
	}, events.Admins)

	// Publish HBBS down event (should be sent)
	bus.Publish(events.HBBSHealth, events.Health{
		Component: "hbbs",
		Up:        false,
		Error:     "timeout",
	}, events.Admins)

	// An agent asks for an approval (sent); its decision is UI-only.
	bus.Publish(events.ApprovalChanged, events.Approval{ID: "apr_1", Status: "approved"}, events.Admins)
	bus.Publish(events.ApprovalRequested, events.Approval{ID: "apr_1", Status: "pending", Summary: "fleet_exec"}, events.Admins)

	// Wait for events to arrive
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		n := len(received)
		mu.Unlock()
		if n >= 3 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(received) != 3 {
		t.Fatalf("received %d webhooks, want 3: %+v", len(received), received)
	}
	if received[2].Event != string(events.ApprovalRequested) {
		t.Errorf("third event = %s, want approval.requested", received[2].Event)
	}

	if received[0].Event != string(events.RelayHealth) {
		t.Errorf("first event = %s, want relay.health", received[0].Event)
	}
	if received[1].Event != string(events.HBBSHealth) {
		t.Errorf("second event = %s, want hbbs.health", received[1].Event)
	}
}

// TestWebhookLogsOnlySchemeAndHost: webhook URLs carry tokens in the path or
// query; send errors must not log them (url.Error repeats the full URL).
func TestWebhookLogsOnlySchemeAndHost(t *testing.T) {
	var buf bytes.Buffer
	svc := New(Config{
		URL: "http://127.0.0.1:1/services/T0/B0/pathtoken123?token=querytoken456",
		Log: slog.New(slog.NewTextHandler(&buf, nil)),
	})
	svc.dispatch(context.Background(), events.Event{Type: events.HBBSHealth, Time: time.Now(), Data: events.Health{Component: "hbbs"}})
	out := buf.String()
	if !strings.Contains(out, "webhook: send error") || !strings.Contains(out, "http://127.0.0.1:1") {
		t.Fatalf("expected a send error naming scheme://host, got %s", out)
	}
	for _, leak := range []string{"pathtoken123", "querytoken456", "/services"} {
		if strings.Contains(out, leak) {
			t.Fatalf("log leaks %q: %s", leak, out)
		}
	}
}

func TestSign(t *testing.T) {
	a := Sign("k", 100, []byte("{}"))
	if a == Sign("k", 101, []byte("{}")) || a == Sign("k", 100, []byte("{} ")) || !strings.HasPrefix(a, "sha256=") {
		t.Fatalf("signature does not bind timestamp and body: %s", a)
	}
}

// TestWebhookResolve: the target is looked up per event, so a URL saved in the
// panel applies without a restart and an empty one stops delivery.
func TestWebhookResolve(t *testing.T) {
	var (
		mu   sync.Mutex
		hits []string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits = append(hits, r.URL.Path+" "+r.Header.Get("X-Signature-256"))
		mu.Unlock()
	}))
	defer srv.Close()

	var target atomic.Value
	target.Store("")
	bus := events.NewBus(nil)
	svc := New(Config{
		Bus:     bus,
		Resolve: func(context.Context) (string, string) { return target.Load().(string), "k" },
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go svc.Run(ctx)
	for bus.Subscribers() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	down := events.Health{Component: "hbbs", Up: false, Error: "timeout"}
	bus.Publish(events.HBBSHealth, down, events.Admins) // no URL yet: dropped
	time.Sleep(100 * time.Millisecond)
	target.Store(srv.URL + "/a")
	bus.Publish(events.HBBSHealth, down, events.Admins)

	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		n := len(hits)
		mu.Unlock()
		if n >= 1 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(hits) != 1 || !strings.HasPrefix(hits[0], "/a sha256=") {
		t.Fatalf("hits: %v", hits)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestWebhookServiceFormats(t *testing.T) {
	expires := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	relayOffline := events.Event{
		Type: events.RelayHealth,
		Time: expires,
		Data: events.RelayState{
			ID:     2,
			Name:   "relay-2",
			Health: "offline",
			Error:  "connection refused",
		},
	}
	relayDegraded := events.Event{
		Type: events.RelayHealth,
		Time: expires,
		Data: events.RelayState{
			ID:     3,
			Name:   "relay-3",
			Health: "degraded",
		},
	}
	hbbsDown := events.Event{
		Type: events.HBBSHealth,
		Time: expires,
		Data: events.Health{
			Component: "hbbs",
			Up:        false,
			Error:     "timeout",
		},
	}
	approvalReq := events.Event{
		Type: events.ApprovalRequested,
		Time: expires,
		Data: events.Approval{
			ID:        "apr_1",
			Status:    "pending",
			Summary:   "fleet_exec",
			Level:     "high",
			Requester: "alice",
			Targets:   3,
			ExpiresAt: expires,
			URL:       "https://panel.example.com/approvals/apr_1",
		},
	}

	t.Run("discord.com and discordapp.com", func(t *testing.T) {
		for _, targetURL := range []string{
			"https://discord.com/api/webhooks/123456/secret-token",
			"https://discordapp.com/api/webhooks/123456/secret-token",
		} {
			var gotReq *http.Request
			var gotBody []byte
			client := &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					gotReq = r
					gotBody, _ = io.ReadAll(r.Body)
					return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader(""))}, nil
				}),
			}
			svc := New(Config{URL: targetURL, Secret: "ignored-secret", Client: client})
			svc.dispatch(context.Background(), relayOffline)

			if gotReq == nil {
				t.Fatalf("no request sent for %s", targetURL)
			}
			if gotReq.URL.String() != targetURL {
				t.Errorf("request URL = %q, want %q", gotReq.URL.String(), targetURL)
			}
			if ct := gotReq.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if sig := gotReq.Header.Get(HeaderSignature); sig != "" {
				t.Errorf("unexpected %s header on discord webhook: %q", HeaderSignature, sig)
			}
			var body struct {
				Content string `json:"content"`
			}
			if err := json.Unmarshal(gotBody, &body); err != nil {
				t.Fatalf("unmarshal discord body: %v (%s)", err, gotBody)
			}
			want := "Relay relay-2 is offline: connection refused"
			if body.Content != want {
				t.Errorf("discord content = %q, want %q", body.Content, want)
			}
		}
	})

	t.Run("discord non-webhook path uses generic format", func(t *testing.T) {
		var gotBody []byte
		var gotReq *http.Request
		client := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotReq = r
				gotBody, _ = io.ReadAll(r.Body)
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
			}),
		}
		svc := New(Config{
			URL:    "https://discord.com/other/endpoint",
			Secret: "s3cr3t",
			Client: client,
			Now:    func() time.Time { return time.Unix(1792152000, 0) },
		})
		svc.dispatch(context.Background(), hbbsDown)

		var p Payload
		if err := json.Unmarshal(gotBody, &p); err != nil {
			t.Fatalf("unmarshal generic payload: %v", err)
		}
		if p.Event != string(events.HBBSHealth) {
			t.Errorf("event = %q, want %q", p.Event, events.HBBSHealth)
		}
		if gotReq.Header.Get(HeaderSignature) == "" || gotReq.Header.Get(HeaderTimestamp) != "1792152000" {
			t.Errorf("missing generic signature/timestamp headers: %v", gotReq.Header)
		}
	})

	t.Run("slack hooks", func(t *testing.T) {
		for _, targetURL := range []string{
			"https://hooks.slack.com/services/T000/B000/XXXX",
			"https://hooks.slack-gov.com/services/T000/B000/YYYY",
		} {
			var gotReq *http.Request
			var gotBody []byte
			client := &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					gotReq = r
					gotBody, _ = io.ReadAll(r.Body)
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok"))}, nil
				}),
			}
			svc := New(Config{URL: targetURL, Client: client})
			svc.dispatch(context.Background(), hbbsDown)

			if gotReq == nil {
				t.Fatalf("no request sent for %s", targetURL)
			}
			if ct := gotReq.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			var body struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(gotBody, &body); err != nil {
				t.Fatalf("unmarshal slack body: %v (%s)", err, gotBody)
			}
			want := "hbbs is down: timeout"
			if body.Text != want {
				t.Errorf("slack text = %q, want %q", body.Text, want)
			}
		}
	})

	t.Run("ntfy.sh and ntfy scheme", func(t *testing.T) {
		cases := []struct {
			name         string
			targetURL    string
			wantReqURL   string
			ev           events.Event
			wantTitle    string
			wantPriority string
			wantBodySub  string
		}{
			{
				name:         "ntfy.sh urgent relay offline",
				targetURL:    "https://ntfy.sh/rdpanel-alerts",
				wantReqURL:   "https://ntfy.sh/rdpanel-alerts",
				ev:           relayOffline,
				wantTitle:    "Relay relay-2 is offline",
				wantPriority: "urgent",
				wantBodySub:  "Relay relay-2 is offline: connection refused",
			},
			{
				name:         "ntfy:// scheme converted to https:// high priority degraded",
				targetURL:    "ntfy://ntfy.example.com/ops-topic?token=tk_123",
				wantReqURL:   "https://ntfy.example.com/ops-topic?token=tk_123",
				ev:           relayDegraded,
				wantTitle:    "Relay relay-3 is degraded",
				wantPriority: "high",
				wantBodySub:  "Relay relay-3 is degraded",
			},
			{
				name:         "ntfy approval requested",
				targetURL:    "https://ntfy.sh/rdpanel-approvals",
				wantReqURL:   "https://ntfy.sh/rdpanel-approvals",
				ev:           approvalReq,
				wantTitle:    "Approval requested (high)",
				wantPriority: "high",
				wantBodySub:  "Approval requested by alice (high)\nfleet_exec\nDevices: 3. Expires 2026-12-12 20:00 UTC.\nDecide in the panel: https://panel.example.com/approvals/apr_1",
			},
			{
				name:         "ntfy default priority",
				targetURL:    "ntfy://ntfy.example.com/general",
				wantReqURL:   "https://ntfy.example.com/general",
				ev:           events.Event{Type: events.DeviceUpdated, Time: expires, Data: events.DeviceUpdate{ID: "dev1"}},
				wantTitle:    "RD Panel: device.updated",
				wantPriority: "default",
				wantBodySub:  "Event device.updated",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var gotReq *http.Request
				var gotBody []byte
				client := &http.Client{
					Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						gotReq = r
						gotBody, _ = io.ReadAll(r.Body)
						return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
					}),
				}
				svc := New(Config{URL: tc.targetURL, Client: client})
				svc.dispatch(context.Background(), tc.ev)

				if gotReq == nil {
					t.Fatal("no request sent")
				}
				if gotReq.URL.String() != tc.wantReqURL {
					t.Errorf("request URL = %q, want %q", gotReq.URL.String(), tc.wantReqURL)
				}
				if ct := gotReq.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
					t.Errorf("Content-Type = %q, want text/plain; charset=utf-8", ct)
				}
				if title := gotReq.Header.Get("Title"); title != tc.wantTitle {
					t.Errorf("Title = %q, want %q", title, tc.wantTitle)
				}
				if prio := gotReq.Header.Get("Priority"); prio != tc.wantPriority {
					t.Errorf("Priority = %q, want %q", prio, tc.wantPriority)
				}
				if string(gotBody) != tc.wantBodySub {
					t.Errorf("body = %q, want %q", string(gotBody), tc.wantBodySub)
				}
			})
		}
	})

	t.Run("ntfy error logging strips token", func(t *testing.T) {
		var buf bytes.Buffer
		client := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return nil, errors.New("connection refused")
			}),
		}
		svc := New(Config{
			URL:    "ntfy://ntfy.example.com/secret-topic?token=supersecret999",
			Log:    slog.New(slog.NewTextHandler(&buf, nil)),
			Client: client,
		})
		svc.dispatch(context.Background(), hbbsDown)
		out := buf.String()
		if !strings.Contains(out, "ntfy://ntfy.example.com") {
			t.Errorf("expected SafeURL in log, got %s", out)
		}
		for _, leak := range []string{"secret-topic", "supersecret999"} {
			if strings.Contains(out, leak) {
				t.Errorf("log leaks %q: %s", leak, out)
			}
		}
	})
}
