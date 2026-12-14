package store

import (
	"strings"
	"testing"
)

func TestApplyStructuredConfigPreservesUnknownKeys(t *testing.T) {
	content := "[tools]\nnode = \"22\"\n\n[settings]\nhttp_timeout = \"30s\"\nkeep_me = true\n\n[env]\nhttp_proxy = \"http://old:1\"\n"
	rt := RuntimeSettings{HTTPTimeout: "45s", HTTPRetries: "2", Offline: "false"}
	px := ProxySettings{HTTP: "http://127.0.0.1:7890", No: "localhost"}
	aliases := []JavaAlias{{Key: "21", Value: "temurin-21"}}
	got, err := ApplyStructuredConfig(content, rt, px, true, aliases)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"node = \"22\"", "http_timeout = \"45s\"", "http_retries = 2",
		"offline = false", "keep_me = true",
		"http_proxy = \"http://127.0.0.1:7890\"",
		"HTTP_PROXY = \"http://127.0.0.1:7890\"",
		"no_proxy = \"localhost\"", "NO_PROXY = \"localhost\"",
		"[tool_alias.java.versions]", "21 = \"temurin-21\"",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("result missing %q:\n%s", want, got)
		}
	}
	rt = ParseRuntimeSettings(got)
	if rt.HTTPTimeout != "45s" || rt.HTTPRetries != "2" || rt.Offline != "false" {
		t.Errorf("round trip runtime = %+v", rt)
	}
	px = ParseProxySettings(got)
	if px.HTTP != "http://127.0.0.1:7890" || px.No != "localhost" {
		t.Errorf("round trip proxy = %+v", px)
	}
	enabled, aliases := ParseJavaAliases(got)
	if !enabled || len(aliases) != 1 || aliases[0].Key != "21" || aliases[0].Value != "temurin-21" {
		t.Errorf("aliases = %v %+v", enabled, aliases)
	}
}

func TestApplyStructuredConfigRemovesEmptySections(t *testing.T) {
	got, _ := ApplyStructuredConfig("[tools]\nnode = \"22\"\n", RuntimeSettings{}, ProxySettings{}, false, nil)
	if strings.Contains(got, "[settings]") || strings.Contains(got, "[env]") || strings.Contains(got, "tool_alias") {
		t.Errorf("empty sections were added:\n%s", got)
	}
}

func TestValidateStructured(t *testing.T) {
	if err := ValidateStructured(RuntimeSettings{HTTPRetries: "-1"}, ProxySettings{}, false, nil, "zh"); err == nil {
		t.Error("negative retries accepted")
	}
	if err := ValidateStructured(RuntimeSettings{}, ProxySettings{HTTP: "127.0.0.1:7890"}, false, nil, "zh"); err == nil {
		t.Error("proxy without scheme accepted")
	}
	if err := ValidateStructured(RuntimeSettings{}, ProxySettings{}, true, nil, "zh"); err == nil {
		t.Error("enabled aliases with no mappings accepted")
	}
}

// TestApplyStructuredConfigKeepsAnUnchangedFile pins the no-surprise rule:
// applying values the file already holds must not touch anything but the env
// mirror keys the dialog always materializes, and a second apply must be byte
// for byte identical.
func TestApplyStructuredConfigKeepsAnUnchangedFile(t *testing.T) {
	content := "[tools]\nnode = \"22\"\n\n[settings]\n# how long a download may take\nhttp_timeout = \"30s\"\nexperimental = true\n\n[env]\nhttp_proxy = \"http://127.0.0.1:7890\" # local clash\n"
	rt := ParseRuntimeSettings(content)
	px := ParseProxySettings(content)
	if rt.HTTPTimeout != "30s" {
		t.Fatalf("setup: http_timeout = %q", rt.HTTPTimeout)
	}
	got, err := ApplyStructuredConfig(content, rt, px, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The settings section keeps its comment, its key order and its values.
	want := "[settings]\n# how long a download may take\nhttp_timeout = \"30s\"\nexperimental = true\n"
	if !strings.Contains(got, want) {
		t.Errorf("an apply with nothing changed rewrote [settings]:\n%q", got)
	}
	if !strings.Contains(got, `http_proxy = "http://127.0.0.1:7890" # local clash`) {
		t.Errorf("the inline comment on a managed line was lost:\n%q", got)
	}
	// The env section materializes the uppercase mirror once; after that the
	// file is stable.
	again, err := ApplyStructuredConfig(got, rt, px, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if again != got {
		t.Errorf("a second apply rewrote the file.\nbefore:\n%q\nafter:\n%q", got, again)
	}
}

// TestApplyStructuredConfigChangesOnlyTheEditedLine checks that one edit
// touches one line: the comment above it and the keys around it stay put.
func TestApplyStructuredConfigChangesOnlyTheEditedLine(t *testing.T) {
	content := "[settings]\n# how long a download may take\nhttp_timeout = \"30s\"\nexperimental = true\n"
	rt := RuntimeSettings{HTTPTimeout: "45s"}
	got, err := ApplyStructuredConfig(content, rt, ProxySettings{}, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "[settings]\n# how long a download may take\nhttp_timeout = \"45s\"\nexperimental = true\n"
	if got != want {
		t.Errorf("result:\n%s\nwant:\n%s", got, want)
	}
}

// TestParseReadsInlineComments keeps a trailing comment from becoming part of
// the value.
func TestParseReadsInlineComments(t *testing.T) {
	rt := ParseRuntimeSettings("[settings]\nhttp_timeout = \"30s\" # half a minute\nhttp_retries = 3 # fast\n")
	if rt.HTTPTimeout != "30s" {
		t.Errorf("quoted value with comment = %q", rt.HTTPTimeout)
	}
	if rt.HTTPRetries != "3" {
		t.Errorf("plain value with comment = %q", rt.HTTPRetries)
	}
}

// TestApplyStructuredConfigKeepsCRLF pins the line endings: a CRLF config
// stays CRLF through an apply, including the no-change case.
func TestApplyStructuredConfigKeepsCRLF(t *testing.T) {
	content := "[settings]\r\nhttp_timeout = \"30s\"\r\n"
	rt := ParseRuntimeSettings(content)
	unchanged, _ := ApplyStructuredConfig(content, rt, ProxySettings{}, false, nil)
	if unchanged != content {
		t.Errorf("no-change apply rewrote CRLF:\n%q", unchanged)
	}
	changed, _ := ApplyStructuredConfig(content, RuntimeSettings{HTTPTimeout: "60s"}, ProxySettings{}, false, nil)
	if changed != "[settings]\r\nhttp_timeout = \"60s\"\r\n" {
		t.Errorf("changed apply lost CRLF:\n%q", changed)
	}
}

// TestValidateStructuredChecksDurations keeps a typo out of the config file:
// mise would fail to parse a non-duration timeout.
func TestValidateStructuredChecksDurations(t *testing.T) {
	if err := ValidateStructured(RuntimeSettings{HTTPTimeout: "abc"}, ProxySettings{}, false, nil, "zh"); err == nil {
		t.Error("a non-duration timeout was accepted")
	}
	if err := ValidateStructured(RuntimeSettings{HTTPTimeout: "a b"}, ProxySettings{}, false, nil, "zh"); err == nil {
		t.Error("a timeout with a space was accepted")
	}
	for _, ok := range []string{"30", "30s", "500ms", "2m", "1h", ""} {
		if err := ValidateStructured(RuntimeSettings{HTTPTimeout: ok}, ProxySettings{}, false, nil, "zh"); err != nil {
			t.Errorf("timeout %q rejected: %v", ok, err)
		}
	}
}

// TestValidateStructuredUsesLanguage keeps validation errors in the language
// the structured settings dialog is showing.
func TestValidateStructuredUsesLanguage(t *testing.T) {
	zh := ValidateStructured(RuntimeSettings{HTTPTimeout: "abc"}, ProxySettings{}, false, nil, "zh")
	if zh == nil || !strings.Contains(zh.Error(), "需要时长格式") {
		t.Errorf("zh error = %v", zh)
	}
	en := ValidateStructured(RuntimeSettings{HTTPTimeout: "abc"}, ProxySettings{}, false, nil, "en")
	if en == nil || !strings.Contains(en.Error(), "needs a duration") {
		t.Errorf("en error = %v", en)
	}
}

// TestApplyStructuredConfigKeepsTheAliasBlock checks that enabling Java
// aliases without editing them leaves an existing block alone.
func TestApplyStructuredConfigKeepsTheAliasBlock(t *testing.T) {
	content := "[tool_alias.java.versions]\n21 = \"temurin-21\"\n22 = \"temurin-22\"\n"
	got, _ := ApplyStructuredConfig(content, RuntimeSettings{}, ProxySettings{}, true, []JavaAlias{
		{Key: "21", Value: "temurin-21"},
		{Key: "22", Value: "temurin-22"},
	})
	if got != content {
		t.Errorf("an unchanged alias block was rewritten:\nbefore:\n%q\nafter:\n%q", content, got)
	}
}
