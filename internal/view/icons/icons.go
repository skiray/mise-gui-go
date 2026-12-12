// Package icons carries the SVG icons the interface uses.
//
// The files are Lucide's, unmodified: the icon set the reference app draws
// with. They are parsed once at startup, as ui.Icon wants, and drawn in the
// text colour of wherever they land.
package icons

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/*.svg
var files embed.FS

var cache = map[string]*ui.SVG{}

// Get returns the named icon, or nil when the name is unknown.
func Get(name string) *ui.SVG {
	if svg, ok := cache[name]; ok {
		return svg
	}
	b, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		return nil
	}
	svg, err := ui.ParseSVG(b)
	if err != nil {
		return nil
	}
	cache[name] = svg
	return svg
}

// Icon draws a named icon; an unknown name draws nothing.
func Icon(name string) ui.Element {
	svg := Get(name)
	if svg == nil {
		return ui.Box()
	}
	return ui.Icon(svg)
}
