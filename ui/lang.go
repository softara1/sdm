package ui

import (
	"embed"
	"encoding/json"
	"strings"
)

// Languages the app can show. Arabic first, English second, then the rest in
// the order they were added. "human" means the strings came from the Sudan
// Net Team; "machine" means they were machine-translated and have not been
// checked by a native speaker. Any key a language lacks falls back to English.
type LangInfo struct {
	Code    string
	Native  string
	RTL     bool
	Quality string
}

var Languages = []LangInfo{
	{"ar", "العربية", true, "human"},
	{"en", "English", false, "human"},
	{"fr", "Français", false, "machine"},
	{"es", "Español", false, "machine"},
	{"de", "Deutsch", false, "machine"},
	{"tr", "Türkçe", false, "machine"},
	{"ru", "Русский", false, "machine"},
	{"id", "Bahasa Indonesia", false, "machine"},
}

//go:embed lang/*.json
var langFS embed.FS

func init() {
	ents, err := langFS.ReadDir("lang")
	if err != nil {
		return
	}
	for _, e := range ents {
		code := strings.TrimSuffix(e.Name(), ".json")
		b, err := langFS.ReadFile("lang/" + e.Name())
		if err != nil {
			continue
		}
		m := map[string]string{}
		if json.Unmarshal(b, &m) != nil {
			continue
		}
		if tr[code] == nil {
			tr[code] = map[string]string{}
		}
		for k, v := range m {
			tr[code][k] = v
		}
	}
}

// rtl reports whether the current language is written right to left.
func (u *UI) rtl() bool {
	for _, l := range Languages {
		if l.Code == u.Lang {
			return l.RTL
		}
	}
	return false
}

// SetLang switches the app language and remembers it.
func (u *UI) SetLang(code string) {
	for _, l := range Languages {
		if l.Code == code {
			u.Lang = code
			u.saveSettings()
			return
		}
	}
}
