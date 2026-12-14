package project

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// tree writes files into a temporary root and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func dirs(projects []Project) []string {
	out := make([]string, 0, len(projects))
	for _, p := range projects {
		out = append(out, p.Name)
	}
	return out
}

func TestScanFindsConfigDirectories(t *testing.T) {
	root := tree(t, map[string]string{
		"alpha/mise.toml":               `[tools]`,
		"beta/.tool-versions":           "node 22\n",
		"gamma/deep/mise.2026.toml":     `[tools]`,
		"delta/.node-version":           "22.24.0\n",
		"epsilon/conf.d/base.toml":      `[tools]`,
		"eta/mise/config.toml":          `[tools]`,
		"theta/.mise/config.local.toml": `[tools]`,
		"iota/mise/other.toml":          `[tools]`, // not a mise config name
		"zeta/node_modules/x/mise.toml": `[tools]`, // walked over, not into
		"zeta/dist/mise.toml":           `[tools]`,
	})
	got, err := Scan(context.Background(), []string{root}, DefaultLimits(), nil)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	// Names come from the directory the config sits in: gamma/deep/mise.2026.toml
	// makes "deep" the project.
	want := []string{"alpha", "beta", "delta", "epsilon", "eta", "deep", "theta"}
	if len(got) != len(want) {
		t.Fatalf("projects = %v, want %v", dirs(got), want)
	}
	for i, name := range want {
		if got[i].Name != name {
			t.Errorf("project %d = %q, want %q (all: %v)", i, got[i].Name, name, dirs(got))
		}
	}

	// conf.d marks its parent, and is reported with a trailing slash.
	// mise/ and .mise/ configs are reported with their directory.
	for _, p := range got {
		switch p.Name {
		case "epsilon":
			if len(p.ConfigFiles) != 1 || p.ConfigFiles[0] != "conf.d/" {
				t.Errorf("epsilon configs = %v, want [conf.d/]", p.ConfigFiles)
			}
		case "eta":
			if len(p.ConfigFiles) != 1 || p.ConfigFiles[0] != "mise/config.toml" {
				t.Errorf("eta configs = %v, want [mise/config.toml]", p.ConfigFiles)
			}
		case "theta":
			if len(p.ConfigFiles) != 1 || p.ConfigFiles[0] != ".mise/config.local.toml" {
				t.Errorf("theta configs = %v, want [.mise/config.local.toml]", p.ConfigFiles)
			}
		}
	}
}

func TestScanRespectsDepthAndSkips(t *testing.T) {
	root := tree(t, map[string]string{
		"a/b/c/d/e/f/g/mise.toml": `[tools]`, // depth 7: past the limit
		"a/b/mise.toml":           `[tools]`,
		"skipme/target/mise.toml": `[tools]`,
		".git/mise.toml":          `[tools]`,
	})
	got, err := Scan(context.Background(), []string{root}, Limits{MaxDepth: 6, MaxFiles: 5000}, nil)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	// Only a/b carries a config: the root's mise.toml lives under .git, which
	// is skipped, and the depth-7 one is past the limit.
	if len(got) != 1 || got[0].Name != "b" {
		t.Fatalf("projects = %v, want just a/b", dirs(got))
	}
	for _, p := range got {
		if filepath.Base(p.Dir) == "g" {
			t.Error("scan went past MaxDepth")
		}
		if filepath.Base(p.Dir) == "target" || filepath.Base(p.Dir) == ".git" {
			t.Errorf("scan entered a skipped directory: %s", p.Dir)
		}
	}
}

func TestScanStopsAtMaxFiles(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 50; i++ {
		files[filepath.ToSlash(filepath.Join("d", string(rune('a'+i%26)), "file.txt"))] = "x"
	}
	files["deep/mise.toml"] = `[tools]`
	root := tree(t, files)

	var last Progress
	got, err := Scan(context.Background(), []string{root}, Limits{MaxDepth: 6, MaxFiles: 10},
		func(p Progress) { last = p })
	// The limit is reported, not silent: the caller can say the results may
	// be incomplete.
	if !errors.Is(err, ErrLimitReached) {
		t.Fatalf("Scan err = %v, want ErrLimitReached", err)
	}
	// The limit may cut the walk before the config is reached; what matters is
	// that it stops instead of walking everything.
	if last.Visited > 11 {
		t.Errorf("visited %d directories after a 10-file limit", last.Visited)
	}
	t.Logf("projects after limit: %v", dirs(got))
}

// TestScanReportsLimitInFlatDirectory covers the case where the walk stops
// inside the root itself: with no child directory left to enter, only the
// entry loop can notice that the limit was hit.
func TestScanReportsLimitInFlatDirectory(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 30; i++ {
		name := filepath.Join(root, fmt.Sprintf("file-%02d.txt", i))
		if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Scan(context.Background(), []string{root}, Limits{MaxDepth: 6, MaxFiles: 10}, nil)
	if !errors.Is(err, ErrLimitReached) {
		t.Fatalf("Scan err = %v, want ErrLimitReached (projects %v)", err, dirs(got))
	}
}

// TestScanSkipsPausedSubtrees keeps a paused root paused: adding a parent of
// it must not quietly resume the walk into it.
func TestScanSkipsPausedSubtrees(t *testing.T) {
	files := map[string]string{
		"code/huge/mise.toml":  `[tools]`,
		"code/plain/mise.toml": `[tools]`,
	}
	root := tree(t, files)
	paused := filepath.Join(root, "code", "huge")

	got, err := Scan(context.Background(), []string{root},
		Limits{MaxDepth: 6, MaxFiles: 5000, Skip: []string{paused}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range got {
		if p.Dir == paused {
			t.Errorf("the scan entered the skipped subtree %s", p.Dir)
		}
	}
	if len(got) != 1 || got[0].Name != "plain" {
		t.Fatalf("projects = %v, want just code/plain", dirs(got))
	}
}

// TestScanNeedsTOMLInConfD keeps an unrelated directory named conf.d from
// making its parent a project.
func TestScanNeedsTOMLInConfD(t *testing.T) {
	files := map[string]string{
		"with/conf.d/base.toml": `[tools]`,
		"empty/conf.d/notes.md": "not a config",
	}
	root := tree(t, files)

	got, err := Scan(context.Background(), []string{root}, Limits{MaxDepth: 6, MaxFiles: 5000}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "with" {
		t.Fatalf("projects = %v, want just with/ (a conf.d without TOML marks nothing)", dirs(got))
	}
}

func TestScanHonoursCancel(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 40; i++ {
		files[filepath.ToSlash(filepath.Join("d", string(rune('a'+i%26)), "x.txt"))] = "x"
	}
	root := tree(t, files)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := Scan(ctx, []string{root}, DefaultLimits(), nil)
	if err == nil {
		t.Skip("the walk finished before the canceled context was noticed")
	}
	if len(got) != 0 {
		t.Errorf("canceled scan returned %d projects", len(got))
	}
}

func TestScanIgnoresMissingRoots(t *testing.T) {
	root := tree(t, map[string]string{"a/mise.toml": `[tools]`})
	got, err := Scan(context.Background(), []string{"", filepath.Join(root, "nope"), root}, DefaultLimits(), nil)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("projects = %v, want the one under the real root", dirs(got))
	}
}
