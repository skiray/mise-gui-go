package mise

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// fixture reads a JSON file captured from a real machine. Missing fixtures
// fail the test: the spec forbids writing parsers against imagined output.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", name)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("missing fixture %s: run the capture commands in the spec (see §4.5)", p)
	}
	return b
}

func TestDecodeLSObject(t *testing.T) {
	tools, err := DecodeLS(fixture(t, "ls.json"))
	if err != nil {
		t.Fatalf("DecodeLS: %v", err)
	}
	if len(tools) == 0 {
		t.Skip("fixture captured on a machine with no mise-managed tools")
	}
	for name, versions := range tools {
		if name == "" {
			t.Error("object listing produced an empty tool name")
		}
		if len(versions) == 0 {
			t.Errorf("%s: no versions", name)
		}
		for _, v := range versions {
			if v.Version == "" {
				t.Errorf("%s: version without a number", name)
			}
			if v.InstallPath == "" {
				t.Errorf("%s@%s: no install_path", name, v.Version)
			}
		}
	}
}

// TestDecodeLSProjectFixture reads a real project listing: a mise.toml asks
// for a version that is not installed, which is the shape the app meets most
// often on first run.
func TestDecodeLSProjectFixture(t *testing.T) {
	tools, err := DecodeLS(fixture(t, "ls-project.json"))
	if err != nil {
		t.Fatalf("DecodeLS: %v", err)
	}
	if len(tools) == 0 {
		t.Fatal("project fixture is empty: it should hold the requested versions")
	}
	var checked int
	for name, versions := range tools {
		for _, v := range versions {
			if v.Version == "" {
				t.Errorf("%s: a record without a version", name)
			}
			if v.RequestedVersion == "" {
				continue // installed-only records have no request
			}
			checked++
			if v.InstallPath == "" {
				t.Errorf("%s@%s: requested record without install_path", name, v.Version)
			}
			if len(v.Source) == 0 {
				t.Errorf("%s@%s: requested record without a source", name, v.Version)
			}
			if v.Active && !v.Installed {
				// mise can mark a missing version active, but it must say so.
				if v.RequestedVersion == "" {
					t.Errorf("%s@%s: active without a request", name, v.Version)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("project fixture holds no requested_version")
	}
}

func TestDecodeLSArray(t *testing.T) {
	tools, err := DecodeLS(fixture(t, "ls-node.json"))
	if err != nil {
		t.Fatalf("DecodeLS: %v", err)
	}
	versions, ok := tools[""]
	if !ok {
		if len(tools) == 0 {
			t.Skip("fixture captured before any version of this tool was installed")
		}
		t.Fatalf("array listing filed under %v, want the empty key", ToolNames(tools))
	}
	if len(versions) == 0 {
		t.Fatal("fixture holds no versions")
	}
	if tools[""][0].InstallPath == "" {
		t.Error("install_path missing")
	}
	if !tools[""][0].Installed {
		t.Error("the fixture's version is on disk, so installed should be true")
	}
}

func TestDecodeLSEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"empty object", `{}`, 0},
		{"empty array", `[]`, 0},
		{"blank", `   `, 0},
		{"null", `null`, 0},
		{"missing optional fields", `{"node":[{"version":"20.1.0","install_path":"C:\\x","installed":true,"active":false}]}`, 1},
		{"requested but not installed", `{"node":[{"version":"21.0.0","requested_version":"21","install_path":"","installed":false,"active":true}]}`, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tools, err := DecodeLS([]byte(c.in))
			if err != nil {
				t.Fatalf("DecodeLS(%s): %v", c.name, err)
			}
			if got := len(tools); got != c.want {
				t.Fatalf("tools = %d, want %d", got, c.want)
			}
		})
	}
}

func TestDecodeLSRejectsGarbage(t *testing.T) {
	if _, err := DecodeLS([]byte("<html>not json")); err == nil {
		t.Fatal("expected an error for non-JSON output")
	}
}

func TestToolSourceFlattensFields(t *testing.T) {
	var v struct {
		Sources []ToolSource `json:"sources"`
	}
	raw := `{"sources":[{"type":"mise.toml","path":"C:\\p\\mise.toml","requested_version":"21"}]}`
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(v.Sources) != 1 {
		t.Fatalf("sources = %d", len(v.Sources))
	}
	src := v.Sources[0]
	if src.RequestedVersion != "21" {
		t.Errorf("requested_version = %q", src.RequestedVersion)
	}
	if src.Fields["type"] != "mise.toml" || src.Fields["path"] == "" {
		t.Errorf("fields = %v", src.Fields)
	}
	if _, ok := src.Fields["requested_version"]; ok {
		t.Error("requested_version leaked into the flattened fields")
	}
}

func TestDecodeRemoteVersionsObject(t *testing.T) {
	versions, err := DecodeRemoteVersions(fixture(t, "ls-remote-java.json"))
	if err != nil {
		t.Fatalf("DecodeRemoteVersions: %v", err)
	}
	if len(versions) == 0 {
		t.Fatal("fixture holds no versions")
	}
	if versions[0].Version == "" {
		t.Error("version missing")
	}
}

func TestDecodeRemoteVersionsStringArray(t *testing.T) {
	versions, err := DecodeRemoteVersions([]byte(`["1.0.0","1.1.0"]`))
	if err != nil {
		t.Fatalf("DecodeRemoteVersions: %v", err)
	}
	if len(versions) != 2 || versions[1].Version != "1.1.0" {
		t.Fatalf("versions = %+v", versions)
	}
	if versions[0].Prerelease != nil {
		t.Error("a bare version must not claim to be stable or prerelease")
	}
}

func TestDecodeRemoteVersionsPrereleaseFlag(t *testing.T) {
	versions, err := DecodeRemoteVersions([]byte(`[{"version":"1.0.0-rc1","prerelease":true},{"version":"1.0.0"}]`))
	if err != nil {
		t.Fatalf("DecodeRemoteVersions: %v", err)
	}
	if !versions[0].IsPrerelease() {
		t.Error("rc1 should be a prerelease")
	}
	if versions[1].IsPrerelease() {
		t.Error("missing prerelease must not count as a prerelease")
	}
}

func TestDecodeOutdated(t *testing.T) {
	byKey, err := DecodeOutdated(fixture(t, "outdated.json"))
	if err != nil {
		t.Fatalf("DecodeOutdated: %v", err)
	}
	if len(byKey) == 0 {
		t.Skip("no outdated versions on this machine: fixture is empty")
	}
	for key, info := range byKey {
		if info.Key != key {
			t.Errorf("%s: Key = %q", key, info.Key)
		}
		if info.SkillName() != "" && key[:6] != "skill:" {
			t.Errorf("%s: SkillName = %q", key, info.SkillName())
		}
	}
}

func TestDecodeOutdatedEdgeCases(t *testing.T) {
	cases := map[string]int{
		`{}`:   0,
		`null`: 0,
		`{"node":{"name":"node","requested":"20","current":"20.1.0","latest":"21.0.0","bump":null}}`: 1,
	}
	for in, want := range cases {
		byKey, err := DecodeOutdated([]byte(in))
		if err != nil {
			t.Fatalf("DecodeOutdated(%s): %v", in, err)
		}
		if len(byKey) != want {
			t.Errorf("%s: entries = %d, want %d", in, len(byKey), want)
		}
	}
	byKey, _ := DecodeOutdated([]byte(`{"skill:foo":{"requested":"1","latest":"2"}}`))
	for _, info := range byKey {
		if info.SkillName() != "foo" {
			t.Errorf("SkillName = %q, want foo", info.SkillName())
		}
	}
}
