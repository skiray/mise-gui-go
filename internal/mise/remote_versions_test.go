package mise

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersionsNumeric(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"22.10.0", "22.9.0", 1},
		{"21.0.13.1", "21.0.12.2", 1},
		{"1.0.0", "1.0.0", 0},
		{"2.0.0", "10.0.0", -1},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestSuggestedVersionsOnePerMajor(t *testing.T) {
	all := []RemoteVersion{
		{Version: "22.9.0"},
		{Version: "22.10.0"},
		{Version: "21.7.0"},
		{Version: "20.11.0"},
		{Version: "23.0.0-rc1", Rolling: true},
	}
	got := SuggestedVersions(all, 5)
	if len(got) != 3 {
		t.Fatalf("got %d suggestions: %+v", len(got), got)
	}
	want := []string{"22.10.0", "21.7.0", "20.11.0"}
	for i, v := range want {
		if got[i].Version != v {
			t.Errorf("suggestion %d = %q, want %q", i, got[i].Version, v)
		}
	}
	if got := SuggestedVersions(all, 2); len(got) != 2 {
		t.Errorf("limit ignored: %+v", got)
	}
}

func TestMajorKeyFindsTheFirstDigitRun(t *testing.T) {
	cases := map[string]string{
		"22.10.0":              "22",
		"temurin-21.0.5+11":    "21",
		"zulu-jre-javafx-27.3": "27",
		"8u442":                "8",
		"abc":                  "abc",
	}
	for v, want := range cases {
		if got := majorKey(v); got != want {
			t.Errorf("majorKey(%q) = %q, want %q", v, got, want)
		}
	}
}

// TestSuggestedVersionsSpansDistributions pins the java case: versions of one
// major line from different distributions group together and compare by
// number, so the suggestions are distinct major lines, newest first.
func TestSuggestedVersionsSpansDistributions(t *testing.T) {
	all := []RemoteVersion{
		{Version: "temurin-21.0.5+11"},
		{Version: "zulu-21.0.6"},
		{Version: "corretto-21.0.4"},
		{Version: "zulu-jre-javafx-27.30.201.0"},
		{Version: "temurin-17.0.9"},
		{Version: "27.1.0-rc.1", Prerelease: boolPtr(true)},
	}
	got := SuggestedVersions(all, 5)
	want := []string{"zulu-jre-javafx-27.30.201.0", "zulu-21.0.6", "temurin-17.0.9"}
	if len(got) != len(want) {
		t.Fatalf("got %d suggestions: %+v", len(got), got)
	}
	for i, v := range want {
		if got[i].Version != v {
			t.Errorf("suggestion %d = %q, want %q", i, got[i].Version, v)
		}
	}
}

// TestSuggestedVersionsForTheJavaFixture runs the suggestion against the
// listing real mise printed: 16 distributions, thousands of versions. The
// suggestions must be one per major line, newest first, and not five copies
// of whichever distribution name happens to sort last.
func TestSuggestedVersionsForTheJavaFixture(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ls-remote-java.json"))
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	all, err := DecodeRemoteVersions(b)
	if err != nil {
		t.Fatal(err)
	}
	got := SuggestedVersions(all, 5)
	if len(got) != 5 {
		t.Fatalf("got %d suggestions: %+v", len(got), got)
	}
	majors := map[string]bool{}
	for _, v := range got {
		majors[majorKey(v.Version)] = true
	}
	if len(majors) != 5 {
		t.Errorf("suggestions repeat major lines: %+v", got)
	}
	for i := 1; i < len(got); i++ {
		if CompareVersions(coreVersion(got[i].Version), coreVersion(got[i-1].Version)) >= 0 {
			t.Errorf("suggestions are not newest first: %q then %q", got[i-1].Version, got[i].Version)
		}
	}
}

func boolPtr(b bool) *bool { return &b }
