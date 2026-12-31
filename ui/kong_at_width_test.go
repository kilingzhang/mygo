package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A height animated AtWidth grows with what is in it, and takes at once what
// another width makes of it, also on its way.
func TestHeightAnimatesAtItsWidth(t *testing.T) {
	width, text := NewSignal(float32(200)), NewSignal("one")
	const long = "words that take a line of their own and wrap to more as the column that holds them is made narrower than it was"
	tt := NewTester(func() {
		Column().Style(style.Width(func() float32 { return width.Get() })).Children(func() {
			Column().Label("folds").Style(style.Width(style.Fill),
				Animate(&Transition{Animation: Animation{Duration: 200 * time.Millisecond, Ease: Linear}, Height: true, AtWidth: true})).
				Children(func() { Text(text) })
			Box().Label("below").Style(style.Height(10))
		})
	}, 400, 600)
	defer tt.Close()
	at := func() float32 {
		info, ok := tt.AccessNamed("below")
		if !ok {
			t.Fatal("nothing below")
		}
		return info.Bounds.Y
	}
	rest := at()
	text.Set(long)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	half := at()
	tt.Advance(200 * time.Millisecond)
	open := at()
	if half <= rest || half >= open {
		t.Errorf("more text went from %v to %v by %v", rest, open, half)
	}
	width.Set(120)
	tt.Frame()
	narrow := at()
	tt.Advance(300 * time.Millisecond)
	if end := at(); narrow <= open || narrow != end {
		t.Errorf("made narrower it went from %v to %v by %v", open, end, narrow)
	}
	text.Set("one")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if now := at(); now <= rest || now >= narrow {
		t.Errorf("on its way back it stands at %v", now)
	}
	width.Set(150)
	tt.Frame()
	tt.Frame()
	if now := at(); now != rest {
		t.Errorf("made wider on its way it stands at %v, want %v", now, rest)
	}
}
