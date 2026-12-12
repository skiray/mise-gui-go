package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/view/theme"
)

// Placeholder stands in for a page that has no content yet.
func Placeholder(page string) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.Space5),
		s.Gap(theme.Space3), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.RadiusPanel), s.Background(theme.Panel),
	).Children(func() {
		ui.Text("这个页面还没接上").Style(sectionHi)
		ui.Text("页面标识：" + page).Style(body)
	})
}

// Styles shared by several pages.
var (
	// body is running text.
	body = s.Of(s.FontSize(theme.SizeBody), s.TextColor(theme.TextMuted))
	// sectionHi is a card's heading.
	sectionHi = s.Of(s.FontSize(theme.SizeH3), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	// mono is a monospaced line, for commands and diffs.
	mono = s.Of(s.Font("Consolas, JetBrains Mono, monospace"), s.FontSize(theme.SizeBody))
	// actionButton is the plain button used in every card.
	actionButton = s.Of(
		s.Height(34), s.Padding(theme.Space2, theme.Space4),
		s.Radius(theme.RadiusButton),
		s.Background(theme.PanelMuted),
		s.TextColor(theme.Text),
		s.Hover(s.Background(theme.PanelRaised)),
	)
	// rowButton is the small button inside a list row.
	rowButton = s.Of(
		s.Height(26), s.Padding(theme.Space1, theme.Space3),
		s.Radius(theme.RadiusButton),
		s.Background(theme.PanelMuted),
		s.TextColor(theme.TextMuted),
		s.FontSize(theme.SizeCaption),
		s.Hover(s.Background(theme.PanelRaised)),
	)
)
