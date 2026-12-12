package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestToolLogPanelShowsTail checks the install log: the header counts the
// lines and the newest ones are drawn.
func TestToolLogPanelShowsTail(t *testing.T) {
	app := seeded()
	app.Select("java")
	app.WithRemote("java", nil)
	app.WithLog([]string{"downloading", "extracting", "done"})

	tt := ui.NewTester(func() { Tools(app) }, 1100, 800)
	for _, want := range []string{"输出（3 行）", "done"} {
		if !tt.HasText(want) {
			t.Errorf("log panel does not show %q; texts: %v", want, tt.Texts())
		}
	}
}
