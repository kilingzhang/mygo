package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// PerfMetrics tells how many frames a second come, that the window idles,
// and nothing of the frames that only show what it told.
func TestPerfMetrics(t *testing.T) {
	var c *Context
	hue := NewSignal[uint8](0)
	told := 0
	tt := NewTester(func() {
		c = Current()
		Box().Style(style.Width(10), style.Height(10), style.Background(func() style.Color { return style.RGB(hue.Get(), 0, 0) }))
		Text(func() string { told++; m := c.PerfMetrics().Get(); return m.Backend + time.Duration(m.FPS).String() })
	}, 400, 300)
	metrics := func() PerfMetrics { return c.PerfMetrics().Peek() }
	if metrics() != (PerfMetrics{}) {
		t.Fatalf("it tells %+v before it watches", metrics())
	}
	c.SetPerfMonitor(true)
	if m := metrics(); m.Backend != "Software" || m.DrawableWidth != 400 || m.DrawableHeight != 300 {
		t.Errorf("at first it tells %+v", m)
	}
	const frames = 50
	step := func() { tt.Advance(20*time.Millisecond - refresh) } // ends with a Frame
	for range frames {
		hue.Set(hue.Peek() + 1)
		step()
	}
	m := metrics()
	if m.FPS < 45 || m.FPS > 55 || m.FrameInterval <= 0 || m.CPUTime <= 0 {
		t.Errorf("at a frame every 20 ms it tells %+v", m)
	}
	if m.TotalFrames < frames*3/4 || m.TotalFrames > frames+10 {
		t.Errorf("of %d frames it counts %d", frames, m.TotalFrames)
	}
	if told > 10 {
		t.Errorf("it told %d times in a second", told)
	}
	for range 100 {
		step()
	}
	if m := metrics(); m.FPS != 0 || m.FrameInterval != 0 {
		t.Errorf("idle, it tells %+v", m)
	}
	was := told
	for range 200 {
		step()
	}
	if told != was {
		t.Errorf("idle, it goes on telling: %d times", told-was)
	}
	c.SetPerfMonitor(false)
	if metrics() != (PerfMetrics{}) {
		t.Errorf("it tells %+v once it watches no more", metrics())
	}
}
