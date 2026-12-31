package markdown

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The lines of a heading are as high as its style says, not only as far apart
// as those of the text.
func TestHeadingLineHeight(t *testing.T) {
	high := func(line float32) float32 {
		th := &Theme{FontSize: 20, LineHeight: 1.5}
		th.Headings[0] = HeadingStyle{Size: 2, LineHeight: line}
		var el ui.Element
		tt := ui.NewTester(func() {
			ui.Column().Style(style.Width(600)).Children(func() { el = View("# A heading", &Options{Theme: th}).Element })
		}, 600, 300)
		tt.Frame()
		return el.Bounds().H
	}
	if h := high(0); h != 60 {
		t.Errorf("a heading without a height of its own is %v high, want 60", h)
	}
	if h := high(1.25); h != 50 {
		t.Errorf("a heading of 1.25 is %v high, want 50", h)
	}
}
