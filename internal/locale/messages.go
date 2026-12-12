package locale

import (
	"embed"
	"encoding/json"
	"fmt"
)

// files holds one catalogue per supported language, messages/<code>.json.
//
//go:embed messages/*.json
var files embed.FS

// MailText is one e-mail: a subject and paragraphs. Both are text/template
// sources over mail.Data ({{.Title}}, {{code .Code}}, {{link .Link}}); the
// HTML part escapes the data.
type MailText struct {
	Subject string   `json:"subject"`
	Lines   []string `json:"lines"`
}

// OIDCConfirmText holds the strings of the client sign-in confirmation page.
// Hint is a fmt.Sprintf format string taking the minutes left (%d).
type OIDCConfirmText struct {
	Title        string `json:"title"`
	Intro        string `json:"intro"`
	AccountLabel string `json:"account_label"`
	DeviceLabel  string `json:"device_label"`
	IDLabel      string `json:"id_label"`
	CodeLabel    string `json:"code_label"`
	Approve      string `json:"approve"`
	Cancel       string `json:"cancel"`
	Hint         string `json:"hint"`
}

// OIDCText holds the pages a RustDesk client's browser shows during OIDC
// sign-in: the result page (success texts, and fail_title/fail_hint on
// failure), the confirmation page, and optional flowError code translations.
type OIDCText struct {
	Lang      string            `json:"lang"`
	Title     string            `json:"title"`
	Body      string            `json:"body"`
	Button    string            `json:"button"`
	Hint      string            `json:"hint"`
	FailTitle string            `json:"fail_title"`
	FailHint  string            `json:"fail_hint"`
	Confirm   OIDCConfirmText   `json:"confirm"`
	Errors    map[string]string `json:"errors,omitempty"`
}

// Messages are the server-side texts of one language.
type Messages struct {
	// Mail is keyed by the template kind ("verify_email", ...).
	Mail map[string]MailText `json:"mail"`
	OIDC OIDCText            `json:"oidc"`
}

var catalog = mustLoad()

// mustLoad reads the catalogue of every supported language. The files are
// embedded, so a missing or broken one is a build mistake that the package
// tests report long before a binary ships.
func mustLoad() map[string]*Messages {
	out := make(map[string]*Messages, len(supported))
	for _, code := range supported {
		m, err := load(code)
		if err != nil {
			panic(err)
		}
		out[code] = m
	}
	return out
}

func load(code string) (*Messages, error) {
	b, err := files.ReadFile("messages/" + code + ".json")
	if err != nil {
		return nil, fmt.Errorf("locale: no messages for %q: %w", code, err)
	}
	var m Messages
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("locale: messages/%s.json: %w", code, err)
	}
	return &m, nil
}

// For returns the texts of the language a tag names ("ru", "ru-RU"), or of
// Default when that language is not supported.
func For(tag string) *Messages {
	if code := Normalize(tag); code != "" {
		return catalog[code]
	}
	return catalog[Default]
}
