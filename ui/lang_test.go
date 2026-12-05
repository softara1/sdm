package ui

import (
	"strings"
	"testing"
)

func TestEveryLanguageCoversCoreKeys(t *testing.T) {
	for _, l := range Languages {
		m := tr[l.Code]
		if m == nil {
			t.Errorf("%s: no strings", l.Code)
			continue
		}
		if l.Code == "en" || l.Code == "ar" {
			continue
		}
		for k, en := range tr["en"] {
			v, ok := m[k]
			if !ok {
				continue // falls back to English
			}
			if strings.Count(v, "%d") != strings.Count(en, "%d") || strings.Count(v, "%s") != strings.Count(en, "%s") {
				t.Errorf("%s/%s: format verbs differ: %q vs %q", l.Code, k, v, en)
			}
		}
		if len(m) < 120 {
			t.Errorf("%s: only %d strings", l.Code, len(m))
		}
	}
}

func TestFallbackToEnglish(t *testing.T) {
	u := &UI{Lang: "fr"}
	if u.t("schedFrom") != tr["en"]["schedFrom"] {
		t.Fatalf("missing fr key should show English, got %q", u.t("schedFrom"))
	}
	if u.t("paste") != "Coller" {
		t.Fatalf("fr paste %q", u.t("paste"))
	}
	if u.rtl() {
		t.Fatal("fr is not rtl")
	}
	u.Lang = "ar"
	if !u.rtl() {
		t.Fatal("ar is rtl")
	}
}
