package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/bropines/rdpanel/internal/events"
)

// Signature headers. With a secret, X-Signature-256 is
// "sha256=" + hex(HMAC-SHA256(secret, timestamp + "." + body)) where
// timestamp is the X-RDPanel-Timestamp value (Unix seconds); receivers should
// reject stale timestamps to stop replays (docs/configuration.md#webhooks).
const (
	HeaderSignature = "X-Signature-256"
	HeaderTimestamp = "X-RDPanel-Timestamp"
)

// Config configures the webhook dispatcher.
type Config struct {
	URL    string
	Secret string
	// Resolve, when set, returns the URL ("" = off) and secret for each
	// event instead of URL and Secret: the panel setting can change them at
	// runtime.
	Resolve func(context.Context) (url, secret string)
	Bus     *events.Bus
	Log     *slog.Logger
	Client  *http.Client
	Now     func() time.Time
}

// Service subscribes to critical events and sends HTTP POST notifications.
type Service struct {
	cfg    Config
	log    *slog.Logger
	client *http.Client
}

// New creates a new webhook Service.
func New(cfg Config) *Service {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 5 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Service{cfg: cfg, log: cfg.Log, client: cfg.Client}
}

// Sign returns the X-Signature-256 value for body sent at timestamp ts
// (Unix seconds, the X-RDPanel-Timestamp value).
func Sign(secret string, ts int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte{'.'})
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// SafeURL is the scheme and host of a webhook URL: what may be logged (paths
// and queries of webhook URLs often embed tokens).
func SafeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(invalid url)"
	}
	return u.Scheme + "://" + u.Host
}

// URLSecrets are the forms of a webhook URL that may show up in log lines:
// the whole URL and its query (Slack, Teams, ... carry their token in the
// path or query). The service itself only logs scheme://host.
func URLSecrets(raw string) []string {
	if raw == "" {
		return nil
	}
	out := []string{raw}
	if u, err := url.Parse(raw); err == nil && u.RawQuery != "" {
		out = append(out, u.RawQuery)
	}
	return out
}

// safeErr strips the request URL that *url.Error repeats.
func safeErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Op + " " + SafeURL(ue.URL) + ": " + ue.Err.Error()
	}
	return err.Error()
}

// Payload is the JSON structure sent to the webhook endpoint.
type Payload struct {
	Event     string    `json:"event"`
	Timestamp time.Time `json:"timestamp"`
	Data      any       `json:"data"`
}

// Alert reports whether e is sent as an alert (here and to Telegram): relay
// degraded or offline, hbbs/hbbr down, an approval request.
func Alert(e events.Event) bool {
	switch e.Type {
	case events.RelayHealth:
		if st, ok := e.Data.(events.RelayState); ok {
			return st.Health == "offline" || st.Health == "degraded"
		}
		return true
	case events.HBBSHealth:
		if h, ok := e.Data.(events.Health); ok {
			return !h.Up
		}
		return true
	case events.ApprovalRequested, events.ShareLinkUsed:
		return true
	}
	return false
}

// Run listens for critical events on the event bus until ctx is cancelled.
func (s *Service) Run(ctx context.Context) {
	if (s.cfg.URL == "" && s.cfg.Resolve == nil) || s.cfg.Bus == nil {
		return
	}
	sub := s.cfg.Bus.Subscribe(Alert, 64)
	defer sub.Close()

	for {
		ev, err := sub.Next(ctx)
		if err != nil {
			return
		}
		s.dispatch(ctx, ev)
	}
}

type targetFormat uint8

const (
	formatGeneric targetFormat = iota
	formatDiscord
	formatSlack
	formatNtfy
)

// detectTarget inspects the webhook URL to determine the payload format and
// normalized request URL (converting ntfy:// to https://).
func detectTarget(raw string) (format targetFormat, reqURL string) {
	reqURL = raw
	u, err := url.Parse(raw)
	if err != nil {
		return formatGeneric, reqURL
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	switch {
	case (host == "discord.com" || host == "discordapp.com") && strings.HasPrefix(u.Path, "/api/webhooks/"):
		return formatDiscord, reqURL
	case host == "hooks.slack.com" || host == "hooks.slack-gov.com":
		return formatSlack, reqURL
	case scheme == "ntfy":
		uCopy := *u
		uCopy.Scheme = "https"
		return formatNtfy, uCopy.String()
	case host == "ntfy.sh":
		return formatNtfy, reqURL
	default:
		return formatGeneric, reqURL
	}
}

func formatAlert(ev events.Event) (title, body, priority string) {
	switch d := ev.Data.(type) {
	case events.Approval:
		var b strings.Builder
		fmt.Fprintf(&b, "Approval requested by %s (%s)\n%s\n", d.Requester, d.Level, d.Summary)
		fmt.Fprintf(&b, "Devices: %d. Expires %s UTC.", d.Targets, d.ExpiresAt.UTC().Format("2006-01-02 15:04"))
		if d.URL != "" {
			b.WriteString("\nDecide in the panel: " + d.URL)
		}
		title = "Approval requested"
		if d.Level != "" {
			title = fmt.Sprintf("Approval requested (%s)", d.Level)
		}
		return title, b.String(), "high"
	case events.Health:
		msg := fmt.Sprintf("%s is down", d.Component)
		if d.Error != "" {
			msg += ": " + d.Error
		}
		prio := "urgent"
		if d.Up {
			msg = fmt.Sprintf("%s is up", d.Component)
			prio = "default"
		}
		return fmt.Sprintf("%s health alert", d.Component), msg, prio
	case events.RelayState:
		msg := fmt.Sprintf("Relay %s is %s", d.Name, d.Health)
		if d.Error != "" {
			msg += ": " + d.Error
		}
		prio := "default"
		switch d.Health {
		case "offline":
			prio = "urgent"
		case "degraded":
			prio = "high"
		}
		return fmt.Sprintf("Relay %s is %s", d.Name, d.Health), msg, prio
	case events.ShareLinkUse:
		action := "opened"
		if d.Kind == "download" {
			action = "downloaded"
		}
		label := d.Label
		if label == "" {
			label = fmt.Sprintf("#%d", d.ID)
		}
		msg := fmt.Sprintf("Share link %q (owner: %s) %s", label, d.Owner, action)
		if d.IP != "" {
			msg += " from " + d.IP
		}
		return fmt.Sprintf("Share link %s", action), msg, "default"
	default:
		return fmt.Sprintf("RD Panel: %s", ev.Type), fmt.Sprintf("Event %s", ev.Type), "default"
	}
}

func (s *Service) dispatch(ctx context.Context, ev events.Event) {
	target, secret := s.cfg.URL, s.cfg.Secret
	if s.cfg.Resolve != nil {
		target, secret = s.cfg.Resolve(ctx)
	}
	if target == "" {
		return
	}

	kind, reqTarget := detectTarget(target)

	var (
		body        []byte
		contentType = "application/json"
		err         error
		ntfyTitle   string
		ntfyPrio    string
	)

	switch kind {
	case formatDiscord:
		_, msg, _ := formatAlert(ev)
		body, err = json.Marshal(struct {
			Content string `json:"content"`
		}{Content: msg})
	case formatSlack:
		_, msg, _ := formatAlert(ev)
		body, err = json.Marshal(struct {
			Text string `json:"text"`
		}{Text: msg})
	case formatNtfy:
		var msg string
		ntfyTitle, msg, ntfyPrio = formatAlert(ev)
		body = []byte(msg)
		contentType = "text/plain; charset=utf-8"
	default:
		body, err = json.Marshal(Payload{
			Event:     string(ev.Type),
			Timestamp: ev.Time.UTC(),
			Data:      ev.Data,
		})
	}
	if err != nil {
		s.log.Warn("webhook: marshal error", slog.Any("err", err))
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqTarget, bytes.NewReader(body))
	if err != nil {
		s.log.Warn("webhook: request error", slog.String("url", SafeURL(target)), slog.String("err", safeErr(err)))
		return
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", "rdpanel-webhook/1.0")

	switch kind {
	case formatNtfy:
		req.Header.Set("Title", ntfyTitle)
		req.Header.Set("Priority", ntfyPrio)
	case formatGeneric:
		ts := s.cfg.Now().Unix()
		req.Header.Set(HeaderTimestamp, strconv.FormatInt(ts, 10))
		if secret != "" {
			req.Header.Set(HeaderSignature, Sign(secret, ts, body))
		}
	}

	resp, err := s.client.Do(req)
	if err != nil {
		s.log.Warn("webhook: send error", slog.String("url", SafeURL(target)), slog.String("err", safeErr(err)))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		s.log.Warn("webhook: non-2xx status", slog.String("url", SafeURL(target)), slog.Int("status", resp.StatusCode))
	}
}
