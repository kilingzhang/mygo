package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A backdrop that hears scrolling still closes its dialog as it is pressed; one
// that takes presses itself, or a button on it, keeps the dialog.
func TestScrollingBackdropCloses(t *testing.T) {
	open := NewSignal(true)
	var scrolled float32
	clicks := 0
	tt := NewTester(func() {
		DialogBase(open, func(backdrop, panel Element) {
			backdrop.OnScroll(func(ev ScrollEvent) bool {
				scrolled += ev.DY
				return true
			})
			panel.Style(style.Width(100), style.Height(100))
			backdrop.Children(func() {
				ButtonBase().Label("Next").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(30), style.Height(30)).OnClick(func() { clicks++ })
			})
		})
	}, 400, 300)
	tt.Frame()
	tt.Scroll(Point{X: 20, Y: 200}, 0, 50)
	if scrolled != 50 {
		t.Fatalf("the backdrop heard %v of the scrolling", scrolled)
	}
	tt.ClickAt(Point{X: 10, Y: 10})
	if !open.Peek() || clicks != 1 {
		t.Fatalf("a button on the backdrop: open %v, clicks %d", open.Peek(), clicks)
	}
	tt.ClickAt(Point{X: 200, Y: 150})
	if !open.Peek() {
		t.Fatal("a press in the panel closed the dialog")
	}
	tt.ClickAt(Point{X: 20, Y: 200})
	if open.Peek() {
		t.Fatal("a press on the backdrop left the dialog open")
	}
}
