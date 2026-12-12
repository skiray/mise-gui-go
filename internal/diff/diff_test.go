package diff

import (
	"strings"
	"testing"
)

func TestIdentical(t *testing.T) {
	lines := Lines("[tools]\nnode = \"22\"\n", "[tools]\nnode = \"22\"\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %+v", lines)
	}
	for _, l := range lines {
		if l.Kind != Same {
			t.Errorf("line %q marked changed", l.Text)
		}
	}
	if Changed("[a]\n", "[a]\n") {
		t.Error("identical texts reported as changed")
	}
}

func TestChangeOneLine(t *testing.T) {
	lines := Lines("a\nb\nc\n", "a\nB\nc\n")
	var kinds []Kind
	var texts []string
	for _, l := range lines {
		kinds = append(kinds, l.Kind)
		texts = append(texts, l.Text)
	}
	want := []Kind{Same, Removed, Added, Same}
	if len(kinds) != len(want) {
		t.Fatalf("kinds = %v, texts = %v", kinds, texts)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("kind %d = %v, want %v (all: %v)", i, kinds[i], want[i], kinds)
		}
	}
	if texts[1] != "b" || texts[2] != "B" {
		t.Errorf("texts = %v", texts)
	}
}

func TestInsertAndDelete(t *testing.T) {
	added := Lines("a\nc\n", "a\nb\nc\n")
	if got := count(added, Added); got != 1 {
		t.Errorf("added lines = %d, want 1: %+v", got, added)
	}
	if got := count(added, Removed); got != 0 {
		t.Errorf("removed lines = %d, want 0", got)
	}

	removed := Lines("a\nb\nc\n", "a\nc\n")
	if got := count(removed, Removed); got != 1 {
		t.Errorf("removed lines = %d, want 1: %+v", got, removed)
	}
}

func TestEmptyCases(t *testing.T) {
	if got := Lines("", ""); len(got) != 0 {
		t.Errorf("two empty texts = %+v", got)
	}
	fromEmpty := Lines("", "a\nb\n")
	if got := count(fromEmpty, Added); got != 2 {
		t.Errorf("adding to empty = %d added, want 2", got)
	}
	toEmpty := Lines("a\n", "")
	if got := count(toEmpty, Removed); got != 1 {
		t.Errorf("emptying = %d removed, want 1", got)
	}
}

func TestTextRendersSigns(t *testing.T) {
	out := Text("a\nb\n", "a\nc\n")
	if !strings.Contains(out, "- b") || !strings.Contains(out, "+ c") || !strings.Contains(out, "  a") {
		t.Errorf("text = %q", out)
	}
}

func TestTrailingNewlineDoesNotAddALine(t *testing.T) {
	with := Lines("a\n", "a")
	if len(with) != 1 || with[0].Kind != Same {
		t.Errorf("a trailing newline changed the comparison: %+v", with)
	}
}

func count(lines []Line, kind Kind) int {
	n := 0
	for _, l := range lines {
		if l.Kind == kind {
			n++
		}
	}
	return n
}
