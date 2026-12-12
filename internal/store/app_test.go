package store

import (
	"testing"

	"mise-gui-go/internal/mise"
)

// TestGroupToolsSkipsTheSingleToolBucket checks that a listing of one tool,
// which mise files under "", does not become a tool named "".
func TestGroupToolsSkipsTheSingleToolBucket(t *testing.T) {
	got := groupTools(map[string][]mise.ToolVersion{
		"":     {{Version: "22.24.0", Installed: true}},
		"node": {{Version: "22.24.0", Installed: true}},
		"java": {{Version: "21", Installed: false}},
	})
	if len(got) != 2 {
		t.Fatalf("tools = %d, want 2: %+v", len(got), got)
	}
	if got[0].Name != "java" || got[1].Name != "node" {
		t.Errorf("order = %q, %q; want java, node", got[0].Name, got[1].Name)
	}
}

func TestWithToolsSelectsFirst(t *testing.T) {
	app := WithTools([]Tool{
		{Name: "java", Versions: []mise.ToolVersion{{Version: "21"}}},
		{Name: "node", Versions: []mise.ToolVersion{{Version: "22"}}},
	})
	if got := app.Selected.Peek(); got != "java" {
		t.Errorf("selection = %q, want java", got)
	}
	if app.ToolCount.Peek() != 2 || app.VersionCount.Peek() != 2 {
		t.Errorf("counts = %d/%d, want 2/2", app.ToolCount.Peek(), app.VersionCount.Peek())
	}

	app.Select("node")
	if got := app.Selected.Peek(); got != "node" {
		t.Errorf("selection = %q, want node", got)
	}
	if tool, ok := app.Tool("node"); !ok || tool.Name != "node" {
		t.Errorf("Tool(node) = %+v, %v", tool, ok)
	}
}

// TestSetToolsKeepsAValidSelection covers a refresh that drops the selected
// tool: the page must not be left pointing at nothing.
func TestSetToolsKeepsAValidSelection(t *testing.T) {
	app := WithTools([]Tool{
		{Name: "java", Versions: []mise.ToolVersion{{Version: "21"}}},
		{Name: "node", Versions: []mise.ToolVersion{{Version: "22"}}},
	})
	app.Select("node")
	app.setTools([]Tool{{Name: "python", Versions: []mise.ToolVersion{{Version: "3.13"}}}})
	if got := app.Selected.Peek(); got != "python" {
		t.Errorf("selection = %q, want python", got)
	}
	app.setTools(nil)
	if got := app.Selected.Peek(); got != "" {
		t.Errorf("selection = %q, want empty", got)
	}
}

// TestBackendHintTellsDuplicateVersionsApart covers the one case where mise's
// listing needs explaining: two backends installed the same version, and the
// only thing that separates them is the install directory.
func TestBackendHintTellsDuplicateVersionsApart(t *testing.T) {
	tool := Tool{Name: "java", Versions: []mise.ToolVersion{
		{Version: "21.0.5", InstallPath: `C:\Users\me\AppData\Local\mise\installs\java\temurin-21.0.5`},
		{Version: "21.0.5", InstallPath: `D:\other\mise\installs\java\oracle-21.0.5`},
		{Version: "17.0.1", InstallPath: `C:\Users\me\AppData\Local\mise\installs\java\17.0.1`},
	}}

	if got := tool.BackendHint(tool.Versions[0]); got != "temurin-21.0.5" {
		t.Errorf("first hint = %q", got)
	}
	if got := tool.BackendHint(tool.Versions[1]); got != "oracle-21.0.5" {
		t.Errorf("second hint = %q", got)
	}
	// A version only one backend has needs no hint.
	if got := tool.BackendHint(tool.Versions[2]); got != "" {
		t.Errorf("unique version hint = %q, want none", got)
	}
}

func TestLastPathSegmentHandlesBothSeparators(t *testing.T) {
	cases := map[string]string{
		`C:\a\b\c`:       "c",
		"/usr/local/bin": "bin",
		`C:\a\b\`:        "",
		"plain":          "plain",
	}
	for in, want := range cases {
		if got := lastPathSegment(in); got != want {
			t.Errorf("lastPathSegment(%q) = %q, want %q", in, got, want)
		}
	}
}
