package mail

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"

	"github.com/bropines/rdpanel/internal/locale"
)

// Kind selects a transactional template.
type Kind string

// Templates.
const (
	KindTest          Kind = "test"
	KindVerifyEmail   Kind = "verify_email"
	KindLoginCode     Kind = "login_code"
	KindPasswordReset Kind = "password_reset"
)

// Data fills a template.
type Data struct {
	// Title is the panel name (branding title).
	Title    string
	Username string
	// Code is the one-time code (verify_email, login_code).
	Code string
	// Link is the password reset link.
	Link string
	// Minutes is the validity of the code or link.
	Minutes int
	// IP is the client address that triggered the e-mail.
	IP string
}

var textFuncs = texttemplate.FuncMap{
	"code": func(s string) string { return "    " + s },
	"link": func(s string) string { return s },
}

var htmlFuncs = htmltemplate.FuncMap{
	"code": func(s string) htmltemplate.HTML {
		return htmltemplate.HTML(`<span style="font-size:24px;font-weight:bold;letter-spacing:4px;font-family:monospace">` +
			htmltemplate.HTMLEscapeString(s) + `</span>`) //nolint:gosec // escaped
	},
	"link": func(s string) htmltemplate.HTML {
		e := htmltemplate.HTMLEscapeString(s)
		return htmltemplate.HTML(`<a href="` + e + `">` + e + `</a>`) //nolint:gosec // escaped
	},
}

// Render builds the subject and bodies of kind in lang, a language tag
// ("ru", "ru-RU"); unsupported languages get locale.Default. The texts are in
// internal/locale/messages.
func Render(kind Kind, lang string, d Data) (Message, error) {
	t, ok := locale.For(lang).Mail[string(kind)]
	if !ok {
		return Message{}, fmt.Errorf("mail: unknown template %q", kind)
	}
	var m Message
	var err error
	if m.Subject, err = execText(t.Subject, d); err != nil {
		return Message{}, err
	}
	var text, html strings.Builder
	html.WriteString(`<!doctype html><html><body style="font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:1.5;color:#222">`)
	for _, line := range t.Lines {
		s, err := execText(line, d)
		if err != nil {
			return Message{}, err
		}
		text.WriteString(s + "\n\n")
		h, err := execHTML(line, d)
		if err != nil {
			return Message{}, err
		}
		html.WriteString("<p>" + h + "</p>")
	}
	html.WriteString(`<p style="color:#888;font-size:12px">` + htmltemplate.HTMLEscapeString(d.Title) + `</p></body></html>`)
	text.WriteString("-- \n" + d.Title + "\n")
	m.Text, m.HTML = text.String(), html.String()
	return m, nil
}

func execText(src string, d Data) (string, error) {
	t, err := texttemplate.New("").Funcs(textFuncs).Parse(src)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
		return "", err
	}
	return b.String(), nil
}

func execHTML(src string, d Data) (string, error) {
	t, err := htmltemplate.New("").Funcs(htmlFuncs).Parse(src)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
		return "", err
	}
	return b.String(), nil
}
