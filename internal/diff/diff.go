// Package diff compares two texts line by line, for the preview a config save
// shows before it writes anything.
package diff

import "strings"

// Kind is what happened to one line between the two texts.
type Kind int

const (
	// Same is a line both texts have.
	Same Kind = iota
	// Removed is a line only the old text has.
	Removed
	// Added is a line only the new text has.
	Added
)

// Line is one line of the comparison.
type Line struct {
	Kind Kind
	Text string
}

// maxCells bounds the dynamic programming table: a config file is small, and a
// huge file should not freeze the UI for a preview.
const maxCells = 4_000_000

// Lines compares two texts line by line, keeping their order.
//
// It returns the old and new lines interleaved: a removed line, then the lines
// added in its place. Identical texts give only Same lines.
func Lines(oldText, newText string) []Line {
	a := splitLines(oldText)
	b := splitLines(newText)

	if len(a)*len(b) > maxCells {
		// Too big to compare cheaply: report it as a wholesale replacement.
		out := make([]Line, 0, len(a)+len(b))
		for _, l := range a {
			out = append(out, Line{Kind: Removed, Text: l})
		}
		for _, l := range b {
			out = append(out, Line{Kind: Added, Text: l})
		}
		return out
	}

	// lcs[i][j] is the length of the longest common subsequence of a[i:] and
	// b[j:].
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
				continue
			}
			if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}

	out := make([]Line, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			out = append(out, Line{Kind: Same, Text: a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, Line{Kind: Removed, Text: a[i]})
			i++
		default:
			out = append(out, Line{Kind: Added, Text: b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		out = append(out, Line{Kind: Removed, Text: a[i]})
	}
	for ; j < len(b); j++ {
		out = append(out, Line{Kind: Added, Text: b[j]})
	}
	return out
}

// Text renders the comparison the way a patch reads, one sign per line.
func Text(oldText, newText string) string {
	var b strings.Builder
	for _, l := range Lines(oldText, newText) {
		switch l.Kind {
		case Removed:
			b.WriteString("- ")
		case Added:
			b.WriteString("+ ")
		default:
			b.WriteString("  ")
		}
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

// Changed reports whether the two texts differ at all.
func Changed(oldText, newText string) bool { return oldText != newText }

// splitLines splits on newlines, dropping a trailing empty line so a file that
// ends with a newline does not look like it ends with a blank line.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
