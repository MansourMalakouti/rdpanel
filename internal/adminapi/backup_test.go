package adminapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/bropines/rdpanel/internal/runtimecfg"
	"github.com/bropines/rdpanel/internal/store"
)

func TestBackupExportAndImport(t *testing.T) {
	e := newTEnv(t)
	e.user("admin", "admin-pass-123", store.RoleAdmin)
	e.user("user", "user-pass-1234", store.RoleUser)

	admin := e.client()
	if code, _, _ := admin.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "admin", "password": "admin-pass-123",
	}); code != http.StatusOK {
		t.Fatal("admin login failed")
	}

	// Non-admin is forbidden.
	usr := e.client()
	if code, _, _ := usr.do(http.MethodPost, "/auth/login", map[string]any{
		"username": "user", "password": "user-pass-1234",
	}); code != http.StatusOK {
		t.Fatal("user login failed")
	}
	if code, _, _ := usr.do(http.MethodGet, "/backup/export", nil); code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin export, got %d", code)
	}

	// Seed a secret setting + non-secret setting + role + strategy + ACL.
	ctx := context.Background()
	if err := e.st.Settings.Set(ctx, runtimecfg.KeyWebhook, runtimecfg.Webhook{
		URL:       "https://hooks.example.com/secret",
		SecretEnc: []byte("top-secret"),
	}, nil); err != nil {
		t.Fatal(err)
	}
	if err := e.st.Settings.Set(ctx, store.SettingBrandingTitle, "Exported Panel", nil); err != nil {
		t.Fatal(err)
	}
	cr := &store.ControlRole{Name: "ViewOnly", AllowKeyboardMouse: false}
	if err := e.st.ControlRoles.Create(ctx, cr); err != nil {
		t.Fatal(err)
	}
	if err := e.st.ClientStrategies.Create(ctx, &store.ClientStrategy{
		Name:          "LockedDown",
		ConfigOptions: map[string]string{"direct-server": "N"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.st.ConnectionACLs.Create(ctx, &store.ConnectionACL{
		Name:          "AllowView",
		ControlRoleID: &cr.ID,
		Action:        store.ACLActionAllow,
		Priority:      10,
		Enabled:       true,
	}); err != nil {
		t.Fatal(err)
	}

	// Export.
	code, exported, _ := admin.do(http.MethodGet, "/backup/export", nil)
	if code != http.StatusOK {
		t.Fatalf("export: %d %v", code, exported)
	}
	if int(exported["version"].(float64)) != 1 {
		t.Fatalf("unexpected version: %v", exported["version"])
	}
	settingsMap := exported["settings"].(map[string]any)
	if _, hasWebhook := settingsMap[runtimecfg.KeyWebhook]; hasWebhook {
		t.Fatal("secret webhook setting leaked into backup export")
	}
	if settingsMap[store.SettingBrandingTitle] != "Exported Panel" {
		t.Fatalf("expected branding.title in export, got %v", settingsMap)
	}

	// Reject import containing secret settings.
	badBundle := map[string]any{
		"version":           1,
		"control_roles":     []any{},
		"acl_rules":         []any{},
		"client_strategies": []any{},
		"settings": map[string]any{
			runtimecfg.KeyWebhook: map[string]any{"url": "https://evil.example.com"},
		},
	}
	if code, _, _ := admin.do(http.MethodPost, "/backup/import", badBundle); code != http.StatusBadRequest {
		t.Fatalf("expected 400 for disallowed setting in import, got %d", code)
	}

	// Modify exported bundle and import back.
	settingsMap[store.SettingBrandingTitle] = "Restored Panel"
	code, impResp, _ := admin.do(http.MethodPost, "/backup/import", exported)
	if code != http.StatusOK {
		t.Fatalf("import: %d %v", code, impResp)
	}
	gotTitle, err := store.GetOr(ctx, e.st.Settings, store.SettingBrandingTitle, "")
	if err != nil || gotTitle != "Restored Panel" {
		t.Fatalf("expected Restored Panel after import, got %q (err=%v)", gotTitle, err)
	}
}
