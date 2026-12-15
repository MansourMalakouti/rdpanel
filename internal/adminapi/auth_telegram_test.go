package adminapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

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
