package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A handler around a wide table can tell that a sideways scroll belongs to the
// table while that has room that way, and where the pointer is over nothing that
// scrolls sideways.
func TestCanScrollUnderPointer(t *testing.T) {
	for _, list := range []bool{false, true} {
		var c *Context
		var strip ScrollState
		rows := []int{1, 2, 3}
		tt := NewTester(func() {
			c = Current()
			ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				if list {
					List(func() []int { return rows }, func(i int) int { return i }, func(int, ListRow) { Box().Style(style.Height(20)) }).
						RowWidth(800).Style(style.Height(100), style.NoShrink(true)).TrackScroll(&strip)
				} else {
					ScrollView().TrackScroll(&strip).Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Height(100), style.NoShrink(true)).Children(func() {
						Box().Style(style.Width(800), style.Height(80), style.NoShrink(true))
					})
				}
				Box().Style(style.Height(1000), style.NoShrink(true))
			})
		}, 300, 300)
		can := func(dx, dy float32) (is bool) {
			c.Do(func() { is = c.CanScrollUnderPointer(dx, dy) })
			return is
		}
		tt.MoveTo(Point{100, 50})
		if !can(20, 0) || can(-20, 0) || !can(0, 20) || can(0, -20) {
			t.Errorf("list %v, at its start: right %v, left %v, down %v, up %v", list, can(20, 0), can(-20, 0), can(0, 20), can(0, -20))
		}
		strip.ScrollTo(100, 0)
		tt.Frame()
		if !can(20, 0) || !can(-20, 0) {
			t.Errorf("list %v, in its middle: right %v, left %v", list, can(20, 0), can(-20, 0))
		}
		tt.MoveTo(Point{100, 200})
		if can(20, 0) || can(-20, 0) {
			t.Errorf("list %v: something beside it scrolls sideways", list)
		}
	}
}

func TestPointerTellsWhatMovedLast(t *testing.T) {
	var c *Context
	tt := NewTester(func() {
		c = Current()
		Box().Style(style.Width(200), style.Height(200))
	}, 200, 200)
	defer tt.Close()
	tt.MoveTo(Point{20, 20})
	if got := c.Pointer(); got != PointerMouse {
		t.Fatalf("after the mouse moved: %v", got)
	}
	tt.FingerDown(Point{40, 40})
	tt.FingerUp(Point{40, 40})
	if got := c.Pointer(); got != PointerTouch {
		t.Fatalf("after a finger: %v", got)
	}
}
