package adminapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bropines/rdpanel/internal/config"
	"github.com/bropines/rdpanel/internal/httpx"
	"github.com/bropines/rdpanel/internal/loginlog"
	"github.com/bropines/rdpanel/internal/metrics"
	"github.com/bropines/rdpanel/internal/store"
)

const telegramAuthMaxAge = 5 * time.Minute

type telegramAuthInput struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoURL  string `json:"photo_url"`
	AuthDate  int64  `json:"auth_date"`
	Hash      string `json:"hash"`
}

func telegramBotID(token string) string {
	if !config.TelegramBotTokenRe.MatchString(token) {
		return ""
	}
	id, _, ok := strings.Cut(token, ":")
	if !ok {
		return ""
	}
	return id
}

// VerifyTelegramAuth verifies a Telegram Login Widget payload against botToken
// according to https://core.telegram.org/widgets/login#checking-authorization.
func VerifyTelegramAuth(botToken string, payload telegramAuthInput, now time.Time) error {
	if botToken == "" {
		return errors.New("telegram bot token not configured")
	}
	if payload.ID == 0 || payload.AuthDate <= 0 || strings.TrimSpace(payload.Hash) == "" {
		return errors.New("missing required telegram auth fields")
	}
	authTime := time.Unix(payload.AuthDate, 0)
	if now.Sub(authTime) > telegramAuthMaxAge || authTime.Sub(now) > telegramAuthMaxAge {
		return errors.New("telegram auth expired")
	}

	lines := []string{
		"auth_date=" + strconv.FormatInt(payload.AuthDate, 10),
		"id=" + strconv.FormatInt(payload.ID, 10),
	}
	if payload.FirstName != "" {
		lines = append(lines, "first_name="+payload.FirstName)
	}
	if payload.LastName != "" {
		lines = append(lines, "last_name="+payload.LastName)
	}
	if payload.PhotoURL != "" {
		lines = append(lines, "photo_url="+payload.PhotoURL)
	}
	if payload.Username != "" {
		lines = append(lines, "username="+payload.Username)
	}
	sort.Strings(lines)
	dataCheck := strings.Join(lines, "\n")

	secret := sha256.Sum256([]byte(botToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(dataCheck))
	expected := mac.Sum(nil)

	got, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(payload.Hash)))
	if err != nil || !hmac.Equal(expected, got) {
		return errors.New("invalid telegram auth signature")
	}
	return nil
}

func (c *authCore) handleTelegramLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	enabled, err := store.GetOr(ctx, c.d.Store.Settings, SettingTelegramLoginEnabled, false)
	if err != nil {
		internalError(w)
		return
	}
	token, _, _ := c.d.rt().Telegram(ctx)
	if !enabled || telegramBotID(token) == "" {
		httpx.WriteError(w, http.StatusConflict, "telegram_login_disabled", "Telegram login is not enabled")
		return
	}

	ipKey := limitIP + httpx.ClientIPKey(r)
	if ok, wait := c.allow(ipKey); !ok {
		c.d.Telemetry.Login(metrics.SurfacePanel, metrics.MethodOther, metrics.ResultRateLimited)
		rateLimited(w, wait)
		return
	}

	var req telegramAuthInput
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := VerifyTelegramAuth(token, req, c.d.Store.Now()); err != nil {
		c.fail(ipKey)
		c.record(ctx, r, loginlog.Event{Method: "telegram", UsernameAttempted: req.Username, FailureReason: "telegram_invalid"})
		httpx.WriteError(w, http.StatusUnauthorized, "telegram_invalid", "invalid or expired Telegram authorization")
		return
	}

	user, err := c.d.Store.Users.GetByTelegramID(ctx, strconv.FormatInt(req.ID, 10))
	if errors.Is(err, store.ErrNotFound) {
		c.fail(ipKey)
		c.record(ctx, r, loginlog.Event{Method: "telegram", UsernameAttempted: req.Username, FailureReason: "unknown_user"})
		httpx.WriteError(w, http.StatusUnauthorized, "telegram_not_linked", "no user is linked to this Telegram account")
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	if !user.CanSignIn() {
		c.fail(ipKey, userKey(user.Username))
		c.record(ctx, r, loginlog.Event{UserID: &user.ID, Method: "telegram", UsernameAttempted: user.Username, FailureReason: "disabled"})
		httpx.WriteError(w, http.StatusForbidden, "user_disabled", "account is disabled")
		return
	}

	enrolled, err := c.totp.enrolled(ctx, user.ID)
	if err != nil {
		internalError(w)
		return
	}
	if enrolled {
		if _, _, err := c.sess.create(ctx, w, r, user, true); err != nil {
			internalError(w)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, loginResponse{MFARequired: true, MFAMethods: c.mfaMethods(ctx, user.ID)})
		return
	}
	need, err := c.emailFactorRequired(r, user)
	if err != nil {
		internalError(w)
		return
	}
	if need {
		if err := c.mail.SendLoginCode(ctx, user, httpx.ClientIPString(r)); err != nil {
			c.writeMailError(w, r, err)
			return
		}
		if _, _, err := c.sess.create(ctx, w, r, user, true); err != nil {
			internalError(w)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, loginResponse{MFARequired: true, MFAMethods: []string{mfaMethodEmail},
			EmailHint: loginEmailHint(user)})
		return
	}

	c.completeLogin(w, r, user, "telegram", metrics.MethodOther, ipKey, userKey(user.Username))
}

func (c *authCore) handleLinkMyTelegram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s := CurrentSession(ctx)
	token, _, _ := c.d.rt().Telegram(ctx)
	if telegramBotID(token) == "" {
		httpx.WriteError(w, http.StatusConflict, "telegram_not_configured", "Telegram bot token is not configured")
		return
	}
	var req telegramAuthInput
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := VerifyTelegramAuth(token, req, c.d.Store.Now()); err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "telegram_invalid", "invalid or expired Telegram authorization")
		return
	}
	tgID := strconv.FormatInt(req.ID, 10)
	tgUser := strings.TrimSpace(req.Username)
	err := c.d.Store.Users.SetTelegram(ctx, s.User.ID, tgID, tgUser)
	if errors.Is(err, store.ErrConflict) {
		conflict(w, "telegram_already_linked", "this Telegram account is already linked to another user")
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	c.audit(ctx, r, "user.telegram_link", "user", strconv.FormatInt(s.User.ID, 10),
		map[string]any{"telegram_username": tgUser})
	fresh, err := c.d.Store.Users.GetByID(ctx, s.User.ID)
	if err != nil {
		internalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, NewUserDTO(fresh, s.TOTPEnabled))
}

func (c *authCore) handleUnlinkMyTelegram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s := CurrentSession(ctx)
	if err := c.d.Store.Users.SetTelegram(ctx, s.User.ID, "", ""); err != nil {
		internalError(w)
		return
	}
	c.audit(ctx, r, "user.telegram_unlink", "user", strconv.FormatInt(s.User.ID, 10), nil)
	w.WriteHeader(http.StatusNoContent)
}

func (a *resources) handleUnlinkUserTelegram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := a.loadUser(w, r)
	if u == nil {
		return
	}
	if err := a.d.Store.Users.SetTelegram(ctx, u.ID, "", ""); err != nil {
		a.writeStoreErr(w, r, "unlink telegram", err)
		return
	}
	a.audit(ctx, r, "user.telegram_unlink", "user", idStr(u.ID), map[string]any{"username": u.Username})
	w.WriteHeader(http.StatusNoContent)
}
