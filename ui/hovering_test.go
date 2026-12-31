package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

func TestHoveringPressing(t *testing.T) {
	handled := 0
	AfterHandlers(func() { handled++ })
	defer AfterHandlers(nil)
	var over, down Reader[bool]
	tt := NewTester(func() {
		b := ButtonBase().Style(style.Width(40), style.Height(20))
		over, down = b.Hovering(), b.Pressing()
		if b.Hovering() != over || b.Pressing() != down {
			t.Error("asked again it is another reader")
		}
	}, 100, 100)
	want := func(when string, o, d bool) {
		t.Helper()
		if over.Peek() != o || down.Peek() != d {
			t.Errorf("%s: over %v, pressed %v", when, over.Peek(), down.Peek())
		}
	}
	want("at first", false, false)
	before := handled
	tt.pev(platform.SurfaceEvent{Kind: platform.PointerMove, X: 10, Y: 10})
	want("under the pointer", true, false)
	tt.pev(platform.SurfaceEvent{Kind: platform.PointerDown, X: 10, Y: 10, Clicks: 1})
	want("pressed", true, true)
	if handled != before {
		t.Errorf("%d handlers ran", handled-before)
	}
	tt.Release(Point{X: 10, Y: 10})
	want("let go", true, false)
	tt.MoveTo(Point{X: 90, Y: 90})
	want("left", false, false)
}
