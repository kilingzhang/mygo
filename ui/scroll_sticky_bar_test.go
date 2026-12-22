package ui

import "testing"

// A container scrolling only sideways that reaches below the view keeps its
// bar at the bottom of what shows, where the pointer can drag it.
func TestSidewaysBarStaysInView(t *testing.T) {
	var s ScrollState
	tt := NewTester(func(c *Context) {
		Scroll(c).Fill().Children(func() {
			ScrollHorizontal(c).TrackScroll(&s).Children(func() {
				Box(c).Width(1200).Height(2000).Shrink(0)
			})
		})
	}, 400, 300)
	tt.SetPreferences(Preferences{AlwaysShowScrollbars: true, TextScale: 1})
	tt.Frame()
	tt.Move(20, 294)
	tt.Press(20, 294)
	tt.Move(120, 294)
	tt.Release(120, 294)
	tt.Frame()
	if s.X <= 0 {
		t.Fatalf("dragging the bar at the bottom of the view scrolled to %v", s.X)
	}
}
