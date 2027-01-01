package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A fold taller than the view opens and closes through the part of it in view
// (Transition.InView), also where it began above the view.
func TestHeightAnimatesInView(t *testing.T) {
	rows, scroll := NewSignal(0), &ScrollState{}
	tt := NewTester(func() {
		ScrollView().TrackScroll(scroll).Style(style.Height(style.Fill)).Children(func() {
			Box().Style(style.Height(100), style.NoShrink(true))
			Column().Style(style.NoShrink(true), style.Overflow(style.ClipY),
				Animate(&Transition{Animation: Animation{Duration: 200 * time.Millisecond, Ease: Linear}, Height: true, InView: true})).
				Children(func() {
					Box().Style(style.NoShrink(true), style.Height(func() float32 { return float32(rows.Get()) * 20 }))
				})
			Box().Label("below").Style(style.Height(10), style.NoShrink(true))
		})
	}, 300, 400)
	defer tt.Close()
	at := func() float32 {
		info, ok := tt.AccessNamed("below")
		if !ok {
			t.Fatal("nothing below")
		}
		return info.UnclippedBounds.Y
	}
	// goes sets the rows, and reports the places of what is below halfway and
	// at the end.
	goes := func(n int) (half, end float32) {
		rows.Set(n)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		half = at()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		return half, at()
	}
	if half, end := goes(5000); half < 200 || half > 400 || end != 100100 {
		t.Errorf("opening, what is below stands at %v halfway and at %v in the end", half, end)
	}
	if half, end := goes(5100); half != 102100 || end != half {
		t.Errorf("rows out of sight came step by step: %v, then %v", half, end)
	}
	scroll.ScrollTo(0, 600)
	tt.Frame()
	if half, _ := goes(0); half < -200 || half > 250 {
		t.Errorf("closing from within, what is below stands at %v halfway", half)
	}
	if _, end := goes(0); end != 100 {
		t.Errorf("closed, what is below stands at %v", end)
	}
	if half, end := goes(5); half <= 110 || half >= 190 || end != 200 {
		t.Errorf("a few rows, all in view: %v halfway and %v in the end", half, end)
	}
}
