// Package theme holds the design tokens of the app: one place for colours,
// spacing and radii, so pages never hard-code a hex value.
//
// Every colour is a pair: s.LightDark resolves the light or dark side at paint
// time, so switching the appearance repaints without rebuilding the view tree.
package theme

import (
	s "github.com/egoist/mygo/style"
)

// Colours. s.LightDark(light, dark): the light theme's value comes first.
var (
	BG           = s.LightDark(s.Hex("#F4F7FB"), s.Hex("#0F172A"))
	BGSoft       = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#111B2E"))
	BGDeep       = s.LightDark(s.Hex("#E8EEF7"), s.Hex("#08111E"))
	Panel        = s.LightDark(s.Hex("#F7FAFE"), s.Hex("#101A2B"))
	PanelRaised  = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#16243B"))
	PanelMuted   = s.LightDark(s.Hex("#EAF0F8"), s.Hex("#1A2A43"))
	Border       = s.LightDark(s.Hex("#D7E0EC"), s.Hex("#233552"))
	BorderStrong = s.LightDark(s.Hex("#B7C6D9"), s.Hex("#35507A"))
	Accent       = s.LightDark(s.Hex("#16A34A"), s.Hex("#22C55E"))
	Info         = s.LightDark(s.Hex("#0284C7"), s.Hex("#38BDF8"))
	Warning      = s.LightDark(s.Hex("#D97706"), s.Hex("#F59E0B"))
	Danger       = s.LightDark(s.Hex("#DC2626"), s.Hex("#EF4444"))
	Text         = s.LightDark(s.Hex("#182235"), s.Hex("#F8FAFC"))
	TextMuted    = s.LightDark(s.Hex("#64748B"), s.Hex("#94A3B8"))
	Hover        = s.LightDark(s.Hex("#0284C7"), s.Hex("#38BDF8"))

	// Backdrop: the subtle gradient the whole window sits on, as the
	// reference app paints it.
	BackdropTop    = s.LightDark(s.Hex("#F8FAFD"), s.Hex("#0A1220"))
	BackdropMiddle = s.LightDark(s.Hex("#F1F5FB"), s.Hex("#0F172A"))
	BackdropEnd    = s.LightDark(s.Hex("#E7EEF7"), s.Hex("#08111E"))
	// BackdropGrid is the faint grid line colour.
	BackdropGrid = s.LightDark(s.Hex("#D7E0EC"), s.Hex("#233552"))
)

// Radii, from the design system.
const (
	RadiusPanel  float32 = 22
	RadiusCard   float32 = 24
	RadiusButton float32 = 18
	RadiusInput  float32 = 16
)

// Spacing steps.
const (
	Space1 float32 = 4
	Space2 float32 = 8
	Space3 float32 = 12
	Space4 float32 = 16
	Space5 float32 = 20
	Space6 float32 = 24
	Space8 float32 = 32
)

// Type scale.
const (
	SizeDisplay float32 = 36
	SizeH1      float32 = 28
	SizeH2      float32 = 22
	SizeH3      float32 = 18
	SizeBodyLg  float32 = 16
	SizeBody    float32 = 14
	SizeCaption float32 = 12
)
