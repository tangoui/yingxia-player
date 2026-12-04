package appui

import (
	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
)

// observeBounds associates a rendered node with the matching prototype selector.
func (a *App) observeBounds(selector string, box *ui.Box) *ui.Box {
	a.observeID(selector, box.ID())
	return box
}

func (a *App) measuredBox(c *ui.Context, selector string, opts ...layout.Option) *ui.Box {
	return a.observeBounds(selector, ui.Div(c, opts...))
}

func (a *App) observeID(selector string, id ui.ID) {
	if a.visualBounds != nil {
		a.visualBounds(selector, id)
	}
}
