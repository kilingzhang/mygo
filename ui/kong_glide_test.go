package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A glide to a row far away ends where the row is, slowing down on the way
// there, though the rows it passes are higher or lower than thought.
func TestListGlideFindsItsRow(t *testing.T) {
	for name, height := range map[string]func(i int) float32{
		"higher": func(i int) float32 { return float32(80 + i%3*28) },
		"lower":  func(i int) float32 { return float32(30 + i%3*10) },
		"mixed":  func(i int) float32 { return float32(30 + i*37%200) },
	} {
		for _, how := range map[string]Animation{"spring": Smooth, "curve": {Duration: 300 * time.Millisecond, Ease: EaseOut}} {
			for _, way := range []struct{ from, to int }{{0, 80}, {110, 20}} {
				var l *ListElement[int, int]
				tt := NewTester(func() {
					l = List(ints(121), self, func(i int, r ListRow) {
						Textf("Row %d", i).Style(style.Height(height(i)))
					}).EstimatedRowHeight(90).Style(style.Height(560))
				}, 700, 560)
				l.ScrollTo(way.from, style.Start)
				tt.Frame()
				l.ScrollTo(way.to, style.Start, how)
				tt.Frame()
				var was float32
				seen := false
				for tt.Animating() {
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
					r, ok := rowBox(l, way.to)
					if ok && seen {
						if step := r.Y - was; step*float32(way.from-way.to) < -1 {
							t.Errorf("%s, %v: the row went back by %v at %v", name, way, step, r.Y)
						}
					}
					was, seen = r.Y, ok
				}
				if !seen || was < -1 || was > 1 {
					t.Errorf("%s, %v: the glide ended with the row at %v (%v)", name, way, was, seen)
				}
				tt.Frame()
				if r, _ := rowBox(l, way.to); r.Y != 0 {
					t.Errorf("%s, %v: the row landed at %v", name, way, r.Y)
				}
				tt.Close()
			}
		}
	}
}
