package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// shownHost is a Tester's host that keeps the frames the window showed.
type shownHost struct {
	*headless
	shown int
}

func (h *shownHost) present(s *scene.Scene) {
	h.shown++
	h.headless.present(s)
}

// TestGuessedFramesDoNotShow checks that a frame whose drawing finds the view
// assumed another layout is built again before the window shows one, that a
// view asking in every frame still shows each, and that it is corrected again
// once it has settled.
func TestGuessedFramesDoNotShow(t *testing.T) {
	assumed, real := float32(0), float32(40)
	always := false
	var built int
	tt := NewTester(func(c *Context) {
		built++
		Box(c).Size(100, real).Draw(func(_ *Painter, r Rect) {
			if always || r.H != assumed {
				assumed = r.H
				c.Invalidate()
			}
		})
	}, 200, 200)
	h := &shownHost{headless: tt.h}
	tt.rt.host = h
	frame := func() (builds, shows int) {
		built, h.shown = 0, 0
		tt.rt.changed()
		tt.rt.surfaceFrame()
		return built, h.shown
	}
	if b, s := frame(); b != 1 || s != 1 {
		t.Fatalf("settled view: %d builds, %d shown, want 1 and 1", b, s)
	}
	real = 60
	if b, s := frame(); b != 2 || s != 1 {
		t.Fatalf("corrected view: %d builds, %d shown, want 2 and 1", b, s)
	}
	always = true
	if b, s := frame(); b != 1+maxGuesses || s != 1 {
		t.Fatalf("first frame of a moving view: %d builds, %d shown, want %d and 1", b, s, 1+maxGuesses)
	}
	for range 3 {
		if b, s := frame(); b != 1 || s != 1 {
			t.Fatalf("moving view: %d builds, %d shown, want 1 and 1", b, s)
		}
	}
	always = false
	frame()
	real = 80
	if b, s := frame(); b != 2 || s != 1 {
		t.Fatalf("corrected after moving: %d builds, %d shown, want 2 and 1", b, s)
	}
}
