package mise

import "testing"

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
