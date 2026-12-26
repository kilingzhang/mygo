package ui

import (
	"testing"
	"time"
)

// A text shows up to the rune its end tells, over all its lines, takes the
// room of the whole, and shows more of it without the view built again.
func TestTextUpTo(t *testing.T) {
	const text = "first line\nsecond line\nthird"
	end, builds := 0, 0
	var size Rect
	tt := NewTester(func(c *Context) {
		builds++
		Text(c, text).FontSize(16).TextUpTo(func(p *Painter) int {
			p.After(10 * time.Millisecond)
			return end
		}).DrawOver(func(p *Painter, r Rect) { size = r })
	}, 200, 100)
	ink := func() (rows [3]int) {
		img := tt.Image()
		bg := img.RGBAAt(199, 99)
		for y := range int(size.H) {
			for x := range 200 {
				if img.RGBAAt(int(size.X)+x, int(size.Y)+y) != bg {
					rows[min(2, y*3/int(size.H))]++
				}
			}
		}
		return rows
	}
	full := size
	if got := ink(); got != [3]int{} {
		t.Fatalf("text shows before its first rune: %v", got)
	}
	was, before := [3]int{}, builds
	for i, step := range []struct {
		end  int
		grew [3]bool
	}{{5, [3]bool{true, false, false}}, {10, [3]bool{true, false, false}}, {17, [3]bool{false, true, false}}, {len(text), [3]bool{false, true, true}}} {
		end = step.end
		tt.Advance(10 * time.Millisecond)
		got := ink()
		for row := range got {
			if grew := got[row] > was[row]; grew != step.grew[row] {
				t.Errorf("step %d, up to rune %d: line %d went from %d to %d pixels", i, end, row, was[row], got[row])
			}
		}
		was = got
	}
	if builds != before {
		t.Errorf("the view was built %d times to show more", builds-before)
	}
	if size != full {
		t.Errorf("the text took %v, then %v", full, size)
	}
}
