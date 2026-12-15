// Package telegram sends approval requests and critical alerts to a
// Telegram chat through a bot (notifications only: no buttons, nothing is
// decided from Telegram).
package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bropines/rdpanel/internal/events"
	"github.com/bropines/rdpanel/internal/webhook"
)

// DefaultAPIBase is the Bot API endpoint.
const DefaultAPIBase = "https://api.telegram.org"

// Config configures the notifier.
type Config struct {
	// Resolve returns the bot token and chat id for each message ("" = off)
	// and the topic of a forum group ("" = none): the panel setting can
	// change them at runtime.
	Resolve func(context.Context) (token, chatID, threadID string)
	// ResolveProxy returns an optional proxy URL (http, https, socks5, socks5h).
	ResolveProxy func(context.Context) string
	Locale       string
	Bus          *events.Bus
	Log          *slog.Logger
	Client       *http.Client
	// APIBase replaces DefaultAPIBase (tests).
	APIBase string
}

// Service forwards events to Telegram.
type Service struct {
	cfg Config
}

// New returns a Service.
func New(cfg Config) *Service {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 10 * time.Second}
	}
	if cfg.APIBase == "" {
		cfg.APIBase = DefaultAPIBase
	}
	return &Service{cfg: cfg}
}

// Run forwards the events the webhook sends too until ctx is cancelled.
func (s *Service) Run(ctx context.Context) {
	if s.cfg.Resolve == nil || s.cfg.Bus == nil {
		return
	}
	sub := s.cfg.Bus.Subscribe(webhook.Alert, 64)
	defer sub.Close()
	for {
		ev, err := sub.Next(ctx)
		if err != nil {
			return
		}
		token, chat, thread := s.cfg.Resolve(ctx)
		if token == "" || chat == "" {
			continue
		}
		text := format(ev, s.cfg.Locale)
		if text == "" {
			continue
		}
		if err := s.Send(ctx, token, chat, thread, text); err != nil {
			s.cfg.Log.Warn("telegram: send error", slog.String("err", err.Error()))
		}
	}
}

// Format renders an event as a plain-text message ("" = not sent).
func Format(ev events.Event) string {
	return format(ev, "en")
}

// TestMessage returns the test notification sent to the configured chat.
func TestMessage(locale string) string {
	if locale == "zh" {
		return "RD Panel 测试消息。审批请求和告警将发送到此处。"
	}
	return "RD Panel: test message. Approval requests and alerts will arrive here."
}

var chineseRelayStates = map[string]string{
	"active": "正常", "offline": "离线", "pending": "待探测", "degraded": "性能下降",
}

func format(ev events.Event, locale string) string {
	if locale == "zh" {
		switch d := ev.Data.(type) {
		case events.Approval:
			var b strings.Builder
			fmt.Fprintf(&b, "%s 发起了审批请求（%s）\n%s\n", d.Requester, d.Level, d.Summary)
			fmt.Fprintf(&b, "涉及 %d 台设备，截止时间：%s UTC。", d.Targets, d.ExpiresAt.UTC().Format("2006-01-02 15:04"))
			if d.URL != "" {
				b.WriteString("\n在面板中审批：" + d.URL)
			}
			return b.String()
		case events.Health:
			msg := d.Component + " 已停止运行"
			if d.Error != "" {
				msg += "：" + d.Error
			}
			return msg
		case events.RelayState:
			health := chineseRelayStates[d.Health]
			if health == "" {
				health = d.Health
			}
			return fmt.Sprintf("中继 %s 的状态：%s", d.Name, health)
		case events.ShareLinkUse:
			action := "被打开"
			if d.Kind == "download" {
				action = "被用于下载安装程序"
			}
			label := d.Label
			if label == "" {
				label = fmt.Sprintf("#%d", d.ID)
			}
			msg := fmt.Sprintf("分享链接「%s」（创建者：%s）%s", label, d.Owner, action)
			if d.IP != "" {
				msg += "\n来源 IP：" + d.IP
			}
			return msg
		}
		return ""
	}
	switch d := ev.Data.(type) {
	case events.Approval:
		var b strings.Builder
		fmt.Fprintf(&b, "Approval requested by %s (%s)\n%s\n", d.Requester, d.Level, d.Summary)
		fmt.Fprintf(&b, "Devices: %d. Expires %s UTC.", d.Targets, d.ExpiresAt.UTC().Format("2006-01-02 15:04"))
		if d.URL != "" {
			b.WriteString("\nDecide in the panel: " + d.URL)
		}
		return b.String()
	case events.Health:
		msg := fmt.Sprintf("%s is down", d.Component)
		if d.Error != "" {
			msg += ": " + d.Error
		}
		return msg
	case events.RelayState:
		return fmt.Sprintf("Relay %s is %s", d.Name, d.Health)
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
		return msg
	}
	return ""
}

// Send posts text to chat, into the forum topic thread when it is not "".
// Errors never contain the token.
func (s *Service) Send(ctx context.Context, token, chat, thread, text string) error {
	if len(text) > 4000 {
		end := 4000
		for !utf8.RuneStart(text[end]) {
			end--
		}
		text = text[:end]
	}
	form := url.Values{"chat_id": {chat}, "text": {text}, "disable_web_page_preview": {"true"}}
	if thread != "" {
		form.Set("message_thread_id", thread)
	}
	endpoint := strings.TrimRight(s.cfg.APIBase, "/") + "/bot" + token + "/sendMessage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("telegram: bad request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client, err := s.httpClient(ctx)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // the URL holds the token
		}
		return fmt.Errorf("telegram: %s", strings.ReplaceAll(err.Error(), token, "<token>"))
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	var out struct {
		Description string `json:"description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out)
	desc := strings.ReplaceAll(out.Description, token, "<token>")
	return fmt.Errorf("telegram: HTTP %d: %s", resp.StatusCode, desc)
}

func (s *Service) httpClient(ctx context.Context) (*http.Client, error) {
	if s.cfg.ResolveProxy == nil {
		return s.cfg.Client, nil
	}
	proxyURL := strings.TrimSpace(s.cfg.ResolveProxy(ctx))
	if proxyURL == "" {
		return s.cfg.Client, nil
	}
	tr, err := newProxyTransport(proxyURL)
	if err != nil {
		return nil, err
	}
	timeout := 10 * time.Second
	if s.cfg.Client != nil && s.cfg.Client.Timeout > 0 {
		timeout = s.cfg.Client.Timeout
	}
	return &http.Client{Timeout: timeout, Transport: tr}, nil
}
