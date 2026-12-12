package i18n

import (
	"strings"
	"testing"
)

// TestCatalogsMatch checks that both languages carry every key: a missing
// English entry would silently show Chinese (or the key) to English users.
func TestCatalogsMatch(t *testing.T) {
	for key := range zh {
		if _, ok := en[key]; !ok {
			t.Errorf("en is missing %q", key)
		}
	}
	for key := range en {
		if _, ok := zh[key]; !ok {
			t.Errorf("zh is missing %q", key)
		}
	}
}

func TestT(t *testing.T) {
	if got := T(ZH, "nav.tools"); got != "工具" {
		t.Errorf("zh nav.tools = %q", got)
	}
	if got := T(EN, "nav.tools"); got != "Tools" {
		t.Errorf("en nav.tools = %q", got)
	}
	if got := T(EN, "dash.versions", 3); got != "3 versions" {
		t.Errorf("formatted en = %q", got)
	}
	if got := T(ZH, "dash.versions", 3); got != "共 3 个版本" {
		t.Errorf("formatted zh = %q", got)
	}
}

// TestFallback keeps a typo from blanking the UI: an unknown key shows itself,
// and a key missing from one language falls back to the other.
func TestFallback(t *testing.T) {
	if got := T(EN, "no.such.key"); got != "no.such.key" {
		t.Errorf("unknown key = %q", got)
	}
	zh["only.zh"] = "只有中文"
	defer delete(zh, "only.zh")
	if got := T(EN, "only.zh"); got != "只有中文" {
		t.Errorf("fallback = %q", got)
	}
}

func TestLangHelpers(t *testing.T) {
	if !Valid("zh") || !Valid("en") || Valid("fr") {
		t.Error("Valid is wrong")
	}
	if ZH.Label() != "中文" || EN.Label() != "English" {
		t.Errorf("labels = %q, %q", ZH.Label(), EN.Label())
	}
	if len(Langs()) != 2 {
		t.Errorf("langs = %v", Langs())
	}
}

// TestNoUntranslatedPlaceholders catches entries left as their keys, which is
// how a half-finished translation looks.
func TestNoUntranslatedPlaceholders(t *testing.T) {
	for key, value := range zh {
		if strings.Contains(value, ".") && value == key {
			t.Errorf("zh %q holds its own key", key)
		}
	}
	for key, value := range en {
		if value == key {
			t.Errorf("en %q holds its own key", key)
		}
	}
}
