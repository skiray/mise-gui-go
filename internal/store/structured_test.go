package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStructuredSettingsStageAndSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[tools]\nnode = \"22\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", path)
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	if err := app.OpenConfig(path); err != nil {
		t.Fatal(err)
	}
	app.StructuredHTTPTimeout.Set("45s")
	app.StructuredHTTPRetries.Set("2")
	app.StructuredOffline.Set("false")
	app.StructuredProxyHTTP.Set("http://127.0.0.1:7890")
	app.StructuredJavaEnabled.Set(true)
	app.StructuredAliases.Set("21=temurin-21")
	if err := app.ApplyStructuredSettings(); err != nil {
		t.Fatalf("ApplyStructuredSettings: %v", err)
	}
	if !app.ConfigPending.Peek() {
		t.Fatal("structured edit did not stage a diff")
	}
	if !strings.Contains(app.EditorText(), "node = \"22\"") {
		t.Fatalf("tools section lost: %q", app.EditorText())
	}
	if err := app.ConfirmSave(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{
		"http_timeout = \"45s\"", "http_retries = 2",
		"HTTP_PROXY = \"http://127.0.0.1:7890\"",
		"21 = \"temurin-21\"", "node = \"22\"",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("saved config missing %q:\n%s", want, text)
		}
	}
}

func TestStructuredSettingsRejectsBadProxy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", path)
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	if err := app.OpenConfig(path); err != nil {
		t.Fatal(err)
	}
	app.StructuredProxyHTTP.Set("127.0.0.1:7890")
	if err := app.ApplyStructuredSettings(); err == nil {
		t.Fatal("bad proxy was accepted")
	}
	if app.StructuredError.Peek() == "" || app.ConfigPending.Peek() {
		t.Errorf("bad proxy error=%q pending=%v", app.StructuredError.Peek(), app.ConfigPending.Peek())
	}
}
