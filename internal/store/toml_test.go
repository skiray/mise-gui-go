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
	if err := ValidateStructured(RuntimeSettings{HTTPRetries: "-1"}, ProxySettings{}, false, nil); err == nil {
		t.Error("negative retries accepted")
	}
	if err := ValidateStructured(RuntimeSettings{}, ProxySettings{HTTP: "127.0.0.1:7890"}, false, nil); err == nil {
		t.Error("proxy without scheme accepted")
	}
	if err := ValidateStructured(RuntimeSettings{}, ProxySettings{}, true, nil); err == nil {
		t.Error("enabled aliases with no mappings accepted")
	}
}
