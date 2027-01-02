package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// Frames tell how much of their scale the zoom is, painted whole or in part:
// the renderer places films by the screen's scale, and a film drawn before
// the zoom changed, whose pixels are elsewhere now, is gone at once.
func TestFilmsOfZoomedContent(t *testing.T) {
	var c *Context
	var beside *Signal[style.Color]
	w := newFilmWindow(t, func() {
		c, beside = Current(), NewSignal(style.Hex("#00ff00"))
		slidingSquare(still(float32(50)), 40, still(style.Hex("#ff0000")))
		Box().Style(style.Dynamic(func() style.Attr {
			return style.Of(style.Position(style.Absolute), style.Left(float32(10)), style.Top(float32(70)), style.Width(20), style.Height(10), style.Background(beside.Get()))
		}))
	})
	plays := func() bool { return len(w.films) == 1 }
	screen := w.h.e.scale
	for _, zoom := range []float32{1.05, 1.5, 1, 0.95} {
		c.SetZoom(zoom)
		if w.frame(); plays() {
			t.Fatalf("zoom %v: a film plays where it was before, at %v", zoom, w.films[0].Rect)
		}
		for _, color := range []string{"#0000ff", "#00ff00"} {
			w.until("film", plays)
			w.rests()
			beside.Set(style.Hex(color))
			w.frame()
			if !plays() {
				t.Fatalf("zoom %v: a change beside the film took it away", zoom)
			}
			if got := w.scale / w.zoom; got < screen-.001 || got > screen+.001 {
				t.Fatalf("zoom %v: a frame of scale %v tells of zoom %v, so of a screen of %v, want %v", zoom, w.scale, w.zoom, got, screen)
			}
		}
	}
}
