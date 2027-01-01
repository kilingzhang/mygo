package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// What only draws again is no handler of the app: a window in which something
// moves or a caret blinks would look at all its state with every step.
func TestDrawingAgainIsNoHandler(t *testing.T) {
	heard := 0
	AfterHandlers(func() { heard++ })
	t.Cleanup(func() { AfterHandlers(nil) })
	drawn := 0
	tt := NewTester(func() {
		TextInput(NewSignal("")).AutoFocus()
		Box().Style(style.Width(20), style.Height(20)).Draw(func(p *Painter, _ Rect) {
			drawn++
			p.AnimationFrameRate(30)
		})
		Box().Style(style.Width(20), style.Height(20)).Draw(func(p *Painter, _ Rect) {
			p.RepaintAfter(100 * time.Millisecond)
		})
		Spinner()
	}, 300, 200)
	tt.Frame()
	tt.Advance(time.Second)
	before, were := heard, drawn
	tt.Advance(3 * time.Second)
	// A Tester announces once before each Advance itself.
	if drawn-were < 60 || heard-before > 2 {
		t.Errorf("%d drawings, %d times announced; want many and none but the Tester's own", drawn-were, heard-before)
	}
	c := 0
	tt.Close()
	tt = NewTester(func() { Current().After(time.Second, func() { c++ }) }, 300, 200)
	before = heard
	tt.Advance(2 * time.Second)
	if c != 1 || heard-before < 2 {
		t.Errorf("a timer of the app ran %d times and was announced %d times", c, heard-before)
	}
}
