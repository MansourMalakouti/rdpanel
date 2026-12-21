package locale

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"text/template"

	"gopkg.in/yaml.v3"
)

func TestMatch(t *testing.T) {
	for in, want := range map[string]string{
		"":                             "en",
		"ru-RU,ru;q=0.9,en-US;q=0.8":   "ru",
		"de-AT,de;q=0.9":               "de",
		"en;q=0.8,de;q=0.9":            "de", // q decides, not the order
		"en;q=0.8,zh;q=0.9":            "zh",
		"qaa-ZZ,qaa;q=0.9,ru;q=0.5":    "ru", // unsupported ones are skipped
		"qaa,qab":                      "en",
		"de;q=0,ru;q=0.1":              "ru", // q=0 means "not this one"
		"ru;q=0.5, de;q=0.5":           "ru", // a tie goes to the first listed
		"*":                            "en",
		"ru;q=1.1,de":                  "de", // out-of-range weights are invalid
		"ru;q=abc,de":                  "de", // a broken q drops that entry only
		"  DE-de ":                     "de",
		"dex":                          "en", // a prefix is not a language
		"ru_RU":                        "ru",
		"en-GB;q=0.7,ru-RU;q=0.7,de":   "de",
		"x-klingon,ru-Latn-RU;q=0.3":   "ru",
		"zh-Hant-TW,zh;q=0.9,en;q=0.1": "zh",
	} {
		if got := Match(in); got != want {
			t.Errorf("Match(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestServerLanguageContract(t *testing.T) {
	for _, code := range Supported() {
		t.Run(code, func(t *testing.T) {
			if !Valid(code) || Valid(strings.ToUpper(code)) || Valid(code+"-ZZ") {
				t.Fatal("API must accept only the exact code")
			}
			for _, tag := range []string{code, strings.ToUpper(code) + "-ZZ", code + "_ZZ"} {
				if Normalize(tag) != code || For(tag) != catalog[code] {
					t.Errorf("wrong catalogue for %q", tag)
				}
				if got := Match("qaa, " + tag + ";q=0.7"); got != code {
					t.Errorf("Match(%q) = %q", tag, got)
				}
			}
		})
	}
}

func TestFallback(t *testing.T) {
	for _, tag := range []string{"", "qaa", "qaa-ZZ"} {
		if Valid(tag) || Normalize(tag) != "" || For(tag) != catalog[Default] {
			t.Errorf("expected fallback for %q", tag)
		}
	}
	if Supported()[0] != Default {
		t.Fatal("Default must come first")
	}
}

// The catalogues: one per supported language, none extra, each complete.
func TestMessageFiles(t *testing.T) {
	entries, err := files.ReadDir("messages")
	if err != nil {
		t.Fatal(err)
	}
	var have []string
	for _, e := range entries {
		have = append(have, strings.TrimSuffix(e.Name(), ".json"))
	}
	sameSet(t, "internal/locale/messages", have)
}

var (
	fieldRef = regexp.MustCompile(`\.[A-Z][A-Za-z]*`)
	funcRef  = regexp.MustCompile(`\{\{-?\s*(code|link)\b`)
)

// refs is what a template uses: the data fields and the helper functions.
func refs(src string) []string {
	out := fieldRef.FindAllString(src, -1)
	for _, m := range funcRef.FindAllStringSubmatch(src, -1) {
		out = append(out, m[1]+"()")
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func TestMessagesComplete(t *testing.T) {
	funcs := template.FuncMap{"code": func(s string) string { return s }, "link": func(s string) string { return s }}
	en := catalog[Default]
	if len(en.Mail) == 0 {
		t.Fatal("en has no e-mails")
	}
	for _, code := range supported {
		m := catalog[code]
		for kind, want := range en.Mail {
			got, ok := m.Mail[kind]
			if !ok {
				t.Errorf("%s: e-mail %q missing", code, kind)
				continue
			}
			if strings.TrimSpace(got.Subject) == "" || len(got.Lines) == 0 {
				t.Errorf("%s/%s: empty subject or no lines", code, kind)
			}
			all := got.Subject + "\n" + strings.Join(got.Lines, "\n")
			for _, src := range append([]string{got.Subject}, got.Lines...) {
				if strings.TrimSpace(src) == "" {
					t.Errorf("%s/%s: empty line", code, kind)
				}
				if _, err := template.New("").Funcs(funcs).Parse(src); err != nil {
					t.Errorf("%s/%s: %v", code, kind, err)
				}
			}
			// A translation shows the same data: no code or link may go missing.
			if g, w := refs(all), refs(want.Subject+"\n"+strings.Join(want.Lines, "\n")); !slices.Equal(g, w) {
				t.Errorf("%s/%s uses %v, en uses %v", code, kind, g, w)
			}
		}
		for kind := range m.Mail {
			if _, ok := en.Mail[kind]; !ok {
				t.Errorf("%s: e-mail %q is not in en", code, kind)
			}
		}
		o := m.OIDC
		if !(o.Lang == code || strings.HasPrefix(o.Lang, code+"-")) {
			t.Errorf("%s: oidc.lang = %q", code, o.Lang)
		}
		for name, v := range map[string]string{
			"title": o.Title, "body": o.Body, "button": o.Button, "hint": o.Hint,
			"fail_title": o.FailTitle, "fail_hint": o.FailHint,
			"confirm.title": o.Confirm.Title, "confirm.intro": o.Confirm.Intro,
			"confirm.account_label": o.Confirm.AccountLabel, "confirm.device_label": o.Confirm.DeviceLabel,
			"confirm.id_label": o.Confirm.IDLabel, "confirm.code_label": o.Confirm.CodeLabel,
			"confirm.approve": o.Confirm.Approve, "confirm.cancel": o.Confirm.Cancel,
			"confirm.hint": o.Confirm.Hint,
		} {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s: oidc.%s is empty", code, name)
			}
		}
		if strings.Count(o.Confirm.Hint, "%d") != 1 {
			t.Errorf("%s: oidc.confirm.hint needs one %%d: %q", code, o.Confirm.Hint)
		}
	}
}

// The API contract lists the same languages.
func TestOpenAPILocaleEnum(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "api", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Enum []string `yaml:"enum"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(b, &spec); err != nil {
		t.Fatal(err)
	}
	s, ok := spec.Components.Schemas["Locale"]
	if !ok {
		t.Fatal("api/openapi.yaml has no components.schemas.Locale")
	}
	sameSet(t, "the Locale enum of api/openapi.yaml", s.Enum)
}

// Email settings display names from the UI catalogues. UI-only translations
// are independent of mail and OIDC and need no server registration.
func TestWebLocales(t *testing.T) {
	for _, code := range Supported() {
		path := filepath.Join("..", "..", "web", "src", "i18n", "locales", code+".json")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("missing UI translation for server locale %q: %v", code, err)
		}
	}
}

func sameSet(t *testing.T, where string, have []string) {
	t.Helper()
	have, want := slices.Clone(have), Supported()
	slices.Sort(have)
	slices.Sort(want)
	if !slices.Equal(have, want) {
		t.Errorf("%s has %v, the supported languages are %v (internal/locale/locale.go)", where, have, want)
	}
}
