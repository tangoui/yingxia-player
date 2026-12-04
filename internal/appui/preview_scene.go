package appui

import (
	"math"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/paint"
)

// previewScene draws the prototype's synthetic video frame for headless scenarios.
func (a *App) previewScene(c *ui.Context, hue int, moon bool) {
	ui.Div(c, fillBounds()).Paint(func(l *paint.List, r geom.Rect) {
		if a.previewFrame != nil {
			l.DrawImage(a.previewFrame, r, geom.Radii{})
			return
		}
		top, middle, bottom := 18, 42, 60
		if moon {
			top, middle, bottom = 8, 22, 30
		}
		l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.X, r.Bottom()),
			paint.Stop{Offset: 0, Color: hsl(hue, 50, top)},
			paint.Stop{Offset: .7, Color: hsl(hue+25, 60, middle)},
			paint.Stop{Offset: 1, Color: hsl(hue+50, 70, bottom)})
		sun := geom.Pt(r.X+r.W*.3, r.Y+r.H*.3)
		l.Gradient(paint.Gradient{Kind: paint.GradientRadial, Rect: r, Start: sun, End: geom.Pt(sun.X+r.H*.5, sun.Y),
			Stops: []paint.Stop{{Offset: 0, Color: opacity(hsl(hue+40, 100, 85), 230)},
				{Offset: .2, Color: opacity(hsl(hue+40, 100, 70), 77)}, {Offset: 1, Color: opacity(hsl(hue+40, 100, 60), 0)}}})
		radius := r.H * .06
		l.Fill(geom.R(sun.X-radius, sun.Y-radius, 2*radius, 2*radius), geom.Rad(radius), hsl(hue+40, 90, 90))
		l.Clip(r, geom.Radii{})
		defer l.Pop()
		for i := range 4 {
			ridge := paint.NewPath().MoveTo(r.X, r.Bottom())
			for x := float32(0); x <= r.W+40; x += 40 {
				wave := .5*math.Sin(float64(x)*.004+float64(i)*2) + .3*math.Sin(float64(x)*.011+float64(i)) + .5
				y := r.Y + r.H*(.5+float32(i)*.12-float32(wave)*(.16-float32(i)*.025))
				ridge.LineTo(r.X+x, y)
			}
			l.Path(ridge.LineTo(r.Right(), r.Bottom()).Close(), opacity(hsl(hue-10+i*4, 35+i*5, 28-i*6), uint8((.6+float32(i)*.13)*255)))
		}
		for i := range 5 {
			x, y := r.X+float32(i*260-200), r.Y+r.H*(.12+float32(i)*.06)
			const xRadius, yRadius = 140, 14
			l.Transform(geom.ScaleAround(xRadius/yRadius, 1, geom.Pt(x, y)))
			l.Fill(geom.R(x-yRadius, y-yRadius, 2*yRadius, 2*yRadius), geom.Rad(yRadius), opacity(white, 15))
			l.Pop()
		}
		center := geom.Pt(r.X+r.W/2, r.Y+r.H/2)
		l.Gradient(paint.Gradient{Kind: paint.GradientRadial, Rect: r, Start: center, End: geom.Pt(center.X+r.W*.75, center.Y),
			Stops: []paint.Stop{{Offset: r.H * .3 / (r.W * .75), Color: opacity(black, 0)}, {Offset: 1, Color: opacity(black, 140)}}})
	})
}
