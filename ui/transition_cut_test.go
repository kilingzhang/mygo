package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// An element cut short on the way to its size, as the window is resized or the
// desktop asks for less motion, leaves what is beside it in place too.
func TestSizeCutShortPlacesWhatIsBeside(t *testing.T) {
	for name, cut := range map[string]func(*Tester){
		"less motion": func(tt *Tester) { tt.SetPreferences(Preferences{ReduceMotion: true}) },
		"resized":     func(tt *Tester) { tt.Resize(210, 100) },
	} {
		high := NewSignal(float32(20))
		tt := NewTester(func() {
			Column().Style(style.Height(style.Fill), style.Justify(style.End)).Children(func() {
				Box().Label("grows").Role(RoleRegion).Style(style.Height(high), Animate(&Transition{Animation: Animation{Duration: time.Second}, Height: true}))
			})
		}, 200, 100)
		high.Set(60)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		cut(tt)
		tt.Frame()
		at, ok := tt.AccessNamed("grows")
		if !ok || at.UnclippedBounds.Y != 40 || at.UnclippedBounds.H != 60 {
			t.Errorf("%s: it stands at %v", name, at.UnclippedBounds)
		}
		tt.Close()
	}
}
