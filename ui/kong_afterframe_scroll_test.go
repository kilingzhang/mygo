package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// What runs after a frame reads where the frame scrolled to, not where the
// one before it was.
func TestAfterFrameReadsTheScrollPosition(t *testing.T) {
	var scroll ScrollState
	var line Element
	var saw, at float32
	tt := NewTester(func() {
		ScrollView().TrackScroll(&scroll).Style(style.Height(200)).Children(func() {
			line = Text("Top").Style(style.Height(1000), style.NoShrink(true))
		})
		AfterFrame(func() { saw, at = scroll.Y(), line.Bounds().Y })
	}, 300, 200)
	defer tt.Close()
	top := at
	scroll.ScrollTo(0, 120)
	tt.Frame()
	if saw != 120 || at != top-120 {
		t.Errorf("after the frame the state says %v, and the text is at %v, want 120 and %v", saw, at, top-120)
	}
}
