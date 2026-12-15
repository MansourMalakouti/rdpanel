package adminapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/bropines/rdpanel/internal/telegram"

	"github.com/bropines/rdpanel/internal/store"
)

func signTelegramAuth(botToken string, in telegramAuthInput) telegramAuthInput {
	lines := []string{
		"auth_date=" + strconv.FormatInt(in.AuthDate, 10),
		"id=" + strconv.FormatInt(in.ID, 10),
	}
	if in.FirstName != "" {
		lines = append(lines, "first_name="+in.FirstName)
	}
	if in.LastName != "" {
		lines = append(lines, "last_name="+in.LastName)
	}
	if in.PhotoURL != "" {
		lines = append(lines, "photo_url="+in.PhotoURL)
	}
	if in.Username != "" {
		lines = append(lines, "username="+in.Username)
	}
	sort.Strings(lines)
	secret := sha256.Sum256([]byte(botToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(strings.Join(lines, "\n")))
	in.Hash = hex.EncodeToString(mac.Sum(nil))
	return in
}

func TestVerifyTelegramAuth(t *testing.T) {
	const token = "123456789:ABCdefGHIjklMNOpqrsTUVwxyz"
	now := time.Unix(1700000000, 0)

	valid := signTelegramAuth(token, telegramAuthInput{
		ID:        424242,
		FirstName: "Alice",
		Username:  "alice_tg",
		AuthDate:  now.Add(-30 * time.Second).Unix(),
	})
	if err := VerifyTelegramAuth(token, valid, now); err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}

	// Tampered username fails.
	tampered := valid
	tampered.Username = "mallory"
	if err := VerifyTelegramAuth(token, tampered, now); err == nil {
		t.Fatal("expected error for tampered payload")
	}

	// Wrong token fails.
	if err := VerifyTelegramAuth("999:wrong", valid, now); err == nil {
		t.Fatal("expected error for wrong bot token")
	}

	// Expired (> 5m) fails.
	expired := signTelegramAuth(token, telegramAuthInput{
		ID:       424242,
		AuthDate: now.Add(-6 * time.Minute).Unix(),
	})
	if err := VerifyTelegramAuth(token, expired, now); err == nil {
		t.Fatal("expected error for expired auth_date")
	}
}

func TestTelegramLoginAndLinkFlow(t *testing.T) {
	e := newTEnv(t)
	const botToken = "123456789:ABCdefGHIjklMNOpqrsTUVwxyz1234567890"

	e.user("admin", "admin-pass-123", store.RoleAdmin)
	alice := e.user("alice", "alice-pass-123", store.RoleUser)
	e.user("bob", "bob-pass-1234", store.RoleUser)

	admin := e.client()
	if code, m, _ := admin.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "admin", "password": "admin-pass-123",
	}); code != http.StatusOK {
		t.Fatalf("admin login: %d %v", code, m)
	}

	// 1. Before enabling, /auth/providers has no telegram field.
	anon := e.client()
	_, body, _ := anon.do(http.MethodGet, "/auth/providers", nil)
	if _, ok := body["telegram"]; ok {
		t.Fatalf("expected no telegram provider before enabling: %v", body)
	}

	// 2. Admin configures bot token + enables telegram.login_enabled.
	code, m, _ := admin.do(http.MethodPatch, "/settings", map[string]any{
		"telegram": map[string]any{
			"bot_token":     botToken,
			"login_enabled": true,
		},
	})
	if code != http.StatusOK {
		t.Fatalf("patch settings: %d %v", code, m)
	}
	tgSet := m["telegram"].(map[string]any)
	if tgSet["login_enabled"] != true || tgSet["has_token"] != true {
		t.Fatalf("unexpected telegram settings: %v", tgSet)
	}

	// 3. /auth/providers now exposes bot_id (not token).
	_, body, _ = anon.do(http.MethodGet, "/auth/providers", nil)
	tgOpt, ok := body["telegram"].(map[string]any)
	if !ok || tgOpt["enabled"] != true || tgOpt["bot_id"] != "123456789" {
		t.Fatalf("unexpected /auth/providers telegram: %v", body["telegram"])
	}

	// 4. Link Telegram to alice.
	aliceCl := e.client()
	if code, m, _ := aliceCl.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "alice", "password": "alice-pass-123",
	}); code != http.StatusOK {
		t.Fatalf("alice login: %d %v", code, m)
	}
	payload := signTelegramAuth(botToken, telegramAuthInput{
		ID:        555111,
		FirstName: "Alice",
		Username:  "alice_tg",
		AuthDate:  e.clk.now().Unix(),
	})
	code, meResp, _ := aliceCl.do(http.MethodPost, "/me/telegram", payload)
	if code != http.StatusOK {
		t.Fatalf("link telegram: %d %v", code, meResp)
	}
	if meResp["telegram_linked"] != true || meResp["telegram_username"] != "alice_tg" {
		t.Fatalf("unexpected user dto after link: %v", meResp)
	}

	// 5. Conflict when bob tries to link the same Telegram ID.
	bobCl := e.client()
	if code, m, _ := bobCl.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "bob", "password": "bob-pass-1234",
	}); code != http.StatusOK {
		t.Fatalf("bob login: %d %v", code, m)
	}
	code, _, _ = bobCl.do(http.MethodPost, "/me/telegram", payload)
	if code != http.StatusConflict {
		t.Fatalf("expected 409 conflict linking duplicate telegram, got %d", code)
	}

	// 6. Sign in with Telegram as a fresh client.
	tgCl := e.client()
	code, loginResp, _ := tgCl.do(http.MethodPost, "/auth/telegram", payload)
	if code != http.StatusOK {
		t.Fatalf("telegram login: %d %v", code, loginResp)
	}
	meObj := loginResp["me"].(map[string]any)
	userObj := meObj["user"].(map[string]any)
	if userObj["username"] != "alice" || userObj["telegram_linked"] != true {
		t.Fatalf("unexpected telegram login user: %v", userObj)
	}

	// 7. User unlinks own Telegram.
	code, _, _ = tgCl.do(http.MethodDelete, "/me/telegram", nil)
	if code != http.StatusNoContent {
		t.Fatalf("unlink me telegram: %d", code)
	}
	code, _, _ = anon.do(http.MethodPost, "/auth/telegram", payload)
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after unlink, got %d", code)
	}

	// 8. Re-link and admin unlinks alice via DELETE /users/{id}/telegram.
	code, _, _ = aliceCl.do(http.MethodPost, "/me/telegram", payload)
	if code != http.StatusOK {
		t.Fatalf("re-link: %d", code)
	}
	code, _, _ = admin.do(http.MethodDelete, "/users/"+strconv.FormatInt(alice.ID, 10)+"/telegram", nil)
	if code != http.StatusNoContent {
		t.Fatalf("admin unlink: %d", code)
	}
}

func TestTelegramBotLoginLinkAnd2FA(t *testing.T) {
	var (
		mu       sync.Mutex
		sentMsgs []string
		updates  []telegram.Update
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/getMe"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":     true,
				"result": telegram.BotInfo{ID: 900379005, Username: "rdpanel_test_bot", FirstName: "RD Panel"},
			})
		case strings.HasSuffix(r.URL.Path, "/getUpdates"):
			mu.Lock()
			out := updates
			updates = nil
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": out})
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			_ = r.ParseForm()
			mu.Lock()
			sentMsgs = append(sentMsgs, r.FormValue("text"))
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": map[string]any{}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	e := newTEnv(t)
	e.deps.Telegram = telegram.New(telegram.Config{
		APIBase:      srv.URL,
		Client:       srv.Client(),
		ResolveProxy: func(context.Context) string { return "" },
	})
	r := chi.NewRouter()
	r.Route("/api/v1/admin", func(r chi.Router) { Register(r, e.deps) })
	e.srv.Close()
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	e.user("admin", "admin-pass-123", store.RoleAdmin)
	alice := e.user("alice", "alice-pass-123", store.RoleUser)

	admin := e.client()
	if code, m, _ := admin.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "admin", "password": "admin-pass-123",
	}); code != http.StatusOK {
		t.Fatalf("admin login: %d %v", code, m)
	}

	botToken := "900379005:AAFakeBotTokenForUnitTestsOnly00001"
	code, _, _ := admin.do(http.MethodPatch, "/settings", map[string]any{
		"telegram": map[string]any{"bot_token": botToken, "login_enabled": true},
	})
	if code != http.StatusOK {
		t.Fatalf("enable telegram: %d", code)
	}

	// 1. Link Alice via Bot deep-link.
	aliceCl := e.client()
	if code, m, _ := aliceCl.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "alice", "password": "alice-pass-123",
	}); code != http.StatusOK {
		t.Fatalf("alice login: %d %v", code, m)
	}
	code, startResp, _ := aliceCl.do(http.MethodPost, "/me/telegram/bot/start", nil)
	if code != http.StatusOK {
		t.Fatalf("bot link start: %d %v", code, startResp)
	}
	cid := startResp["challenge_id"].(string)
	botURL := startResp["bot_url"].(string)
	_, startTok, ok := strings.Cut(botURL, "?start=")
	if !ok || startTok == "" {
		t.Fatalf("unexpected bot_url: %q", botURL)
	}

	mu.Lock()
	updates = append(updates, telegram.Update{
		UpdateID: 1,
		Message: &telegram.Message{
			MessageID: 10,
			From:      &telegram.TGUser{ID: 777001, Username: "alice_tg", FirstName: "Alice"},
			Chat:      telegram.TGChat{ID: 777001, Type: "private"},
			Text:      "/start " + startTok,
		},
	})
	mu.Unlock()

	var linked bool
	for range 20 {
		code, pollResp, _ := aliceCl.do(http.MethodPost, "/me/telegram/bot/poll", map[string]any{"challenge_id": cid})
		if code != http.StatusOK {
			t.Fatalf("bot link poll: %d %v", code, pollResp)
		}
		if pollResp["status"] == "linked" {
			linked = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !linked {
		t.Fatal("timed out waiting for bot link confirmation")
	}

	// 2. Sign in via Bot deep-link as a fresh client.
	tgCl := e.client()
	code, startLogin, _ := tgCl.do(http.MethodPost, "/auth/telegram/bot/start", nil)
	if code != http.StatusOK {
		t.Fatalf("bot login start: %d %v", code, startLogin)
	}
	loginCID := startLogin["challenge_id"].(string)
	_, loginTok, _ := strings.Cut(startLogin["bot_url"].(string), "?start=")

	mu.Lock()
	updates = append(updates, telegram.Update{
		UpdateID: 2,
		Message: &telegram.Message{
			MessageID: 11,
			From:      &telegram.TGUser{ID: 777001, Username: "alice_tg", FirstName: "Alice"},
			Chat:      telegram.TGChat{ID: 777001, Type: "private"},
			Text:      "/start " + loginTok,
		},
	})
	mu.Unlock()

	var authed bool
	for range 20 {
		code, pollResp, _ := tgCl.do(http.MethodPost, "/auth/telegram/bot/poll", map[string]any{"challenge_id": loginCID})
		if code != http.StatusOK {
			t.Fatalf("bot login poll: %d %v", code, pollResp)
		}
		if pollResp["me"] != nil {
			authed = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !authed {
		t.Fatal("timed out waiting for bot login confirmation")
	}

	// 3. Enable Telegram 2FA and verify password login requires the 6-digit Telegram code.
	code, mfaSetResp, _ := aliceCl.do(http.MethodPost, "/me/telegram/mfa", map[string]any{"enabled": true})
	if code != http.StatusOK || mfaSetResp["telegram_mfa_enabled"] != true {
		t.Fatalf("enable telegram 2fa: %d %v", code, mfaSetResp)
	}

	cl2 := e.client()
	code, loginResp, _ := cl2.do(http.MethodPost, "/auth/login", map[string]any{
		"username": alice.Username, "password": "alice-pass-123",
	})
	if code != http.StatusOK || loginResp["mfa_required"] != true {
		t.Fatalf("expected mfa_required, got %d %v", code, loginResp)
	}
	methods, _ := loginResp["mfa_methods"].([]any)
	if len(methods) == 0 || methods[0] != "telegram" {
		t.Fatalf("expected telegram mfa_methods, got %v", loginResp["mfa_methods"])
	}

	mu.Lock()
	lastMsg := sentMsgs[len(sentMsgs)-1]
	mu.Unlock()
	m := regexp.MustCompile(`\b(\d{6})\b`).FindStringSubmatch(lastMsg)
	if len(m) < 2 {
		t.Fatalf("no 6-digit code in %q", lastMsg)
	}
	code, mfaResp, _ := cl2.do(http.MethodPost, "/auth/mfa", map[string]any{"code": m[1]})
	if code != http.StatusOK || mfaResp["me"] == nil {
		t.Fatalf("complete telegram 2fa: %d %v", code, mfaResp)
	}

	// Ensure context import is referenced if needed.
	_ = context.Background()
}
