package ui

import (
	"math"
	"time"

	"github.com/egoist/mygo/internal/gpu"
)

// PerfMetrics are what a window's frames cost while SetPerfMonitor watches
// them.
type PerfMetrics struct {
	// Backend is what draws the window, "Metal" or "Software", and
	// DeviceName the GPU's name where it tells one.
	Backend, DeviceName string
	// FPS is how many frames a second the window drew of late, 0 once it
	// idles, and FrameInterval the time between the last two.
	FPS           int
	FrameInterval time.Duration
	// RefreshRate is how many times a second the display refreshes, 0
	// where that is unknown.
	RefreshRate float64
	// DrawableWidth and DrawableHeight are the window's size in pixels.
	DrawableWidth, DrawableHeight int
	// CPUTime and GPUTime are how long the last frame took to make and to
	// draw.
	CPUTime, GPUTime time.Duration
	// TotalFrames is how many frames the window drew since it is watched,
	// SlowFrames how many of them took longer than the display refreshes,
	// and DroppedFrames how many the GPU had no picture for.
	TotalFrames, SlowFrames, DroppedFrames uint64
}

// metricsRenderer is a GPU renderer that times what it draws.
type metricsRenderer interface {
	SetMetrics(enabled bool)
	Metrics() gpu.MetricsSnapshot
}

// perfHost is a host whose frames the GPU draws.
type perfHost interface {
	setGPUMetrics(enabled bool)
	gpuMetrics() (backend string, m gpu.MetricsSnapshot)
}

const (
	// perfEvery is how often the metrics are told while frames come, and
	// perfIdle how long after the last one the window idles.
	perfEvery = 200 * time.Millisecond
	perfIdle  = 1100 * time.Millisecond
	// perfShown is how soon the frame that shows what was told comes.
	perfShown = 50 * time.Millisecond
)

// perfMonitor watches the frames of a window.
type perfMonitor struct {
	e    *engine
	on   bool
	now  PerfMetrics
	told *Signal[PerfMetrics]
	// at are when the frames of the last second ended, last when the last
	// one did, and start when the one on its way began.
	at          []time.Time
	last, start time.Time
	gpuFrames   uint64
	// asked is when it told last, which a frame may come to show, and
	// idled says that the window idled then; since counts the other frames
	// since.
	asked time.Time
	idled bool
	since int
	// cancel stops what tells them next, which waits for the window to idle
	// while rests is set.
	cancel func()
	rests  bool
}

// SetPerfMonitor watches what the window's frames cost, for PerfMetrics,
// or stops that.
func (c *Context) SetPerfMonitor(on bool) {
	p := c.perfMonitor()
	if p.on == on {
		return
	}
	if p.cancel != nil {
		p.cancel()
	}
	*p = perfMonitor{e: c.e, on: on, told: p.told, at: p.at[:0]}
	if h, ok := c.e.host.(perfHost); ok {
		h.setGPUMetrics(on)
	}
	if on {
		p.sync()
	}
	p.told.Set(p.now)
}

// PerfMetrics are what the window's frames cost, told a few times a second
// while they come and once more as the window idles, and zero unless
// SetPerfMonitor watches them.
func (c *Context) PerfMetrics() Reader[PerfMetrics] { return c.perfMonitor().told }

func (c *Context) perfMonitor() *perfMonitor {
	if c.e.perf == nil {
		c.e.perf = &perfMonitor{e: c.e, told: NewSignal(PerfMetrics{})}
	}
	return c.e.perf
}

// sync takes what the display and the GPU tell.
func (p *perfMonitor) sync() {
	e := p.e
	p.now.DrawableWidth = int(math.Round(float64(e.width * e.scale)))
	p.now.DrawableHeight = int(math.Round(float64(e.height * e.scale)))
	if h, ok := e.host.(refreshHost); ok {
		p.now.RefreshRate = float64(h.refreshRate())
	}
	p.now.Backend = "Software"
	if h, ok := e.host.(perfHost); ok {
		backend, m := h.gpuMetrics()
		p.now.Backend, p.now.DeviceName, p.now.GPUTime, p.now.DroppedFrames = backend, m.DeviceName, m.LastGPUTime, m.DroppedFrames
		p.gpuFrames = m.GPUFrames
		if m.DrawableWidth > 0 && m.DrawableHeight > 0 {
			p.now.DrawableWidth, p.now.DrawableHeight = m.DrawableWidth, m.DrawableHeight
		}
	}
}

func (p *perfMonitor) begin() {
	if p != nil && p.on {
		p.start = time.Now()
	}
}

// end counts the frame that begin saw begin.
func (p *perfMonitor) end() {
	if p == nil || !p.on || p.start.IsZero() {
		return
	}
	now, cost := p.e.clock(), time.Since(p.start)
	asked := !p.asked.IsZero() && now.Sub(p.asked) < perfShown
	idled := asked && p.idled
	p.asked, p.idled = time.Time{}, false
	if idled {
		// Only what tells that the window idles.
		return
	}
	p.now.TotalFrames++
	p.now.CPUTime, p.now.FrameInterval = cost, 0
	if d := now.Sub(p.last); !p.last.IsZero() && d < perfIdle/2 {
		p.now.FrameInterval = d
	}
	p.last = now

	old := 0
	for old < len(p.at) && now.Sub(p.at[old]) > time.Second {
		old++
	}
	p.at = append(p.at[:copy(p.at, p.at[old:])], now)
	p.now.FPS = len(p.at)
	if span := now.Sub(p.at[0]); span >= 150*time.Millisecond {
		p.now.FPS = int(math.Round(float64(len(p.at)-1) / span.Seconds()))
	}

	drawn := p.gpuFrames
	p.sync()
	hz := p.now.RefreshRate
	if hz <= 0 {
		hz = 60
	}
	if budget := time.Duration(float64(time.Second) / hz); cost > budget || p.gpuFrames > drawn && p.now.GPUTime > budget {
		p.now.SlowFrames++
	}
	if !asked {
		p.since++
		if p.rests && p.cancel != nil {
			p.cancel()
			p.cancel = nil
		}
	}
	if p.cancel == nil {
		p.tellIn(perfEvery)
	}
}

// tellIn tells the metrics in d, or once the window idles where no frame
// came by then.
func (p *perfMonitor) tellIn(d time.Duration) {
	p.rests = d != perfEvery
	p.cancel = p.e.scheduleDraw(d, func() {
		p.cancel = nil
		if p.since == 0 {
			// None but those that showed what was told.
			if left := perfIdle - p.e.clock().Sub(p.last); left > 0 {
				p.tellIn(left)
				return
			}
			p.at, p.now.FPS, p.now.FrameInterval, p.idled = p.at[:0], 0, 0, true
		}
		p.sync()
		p.asked, p.since = p.e.clock(), 0
		p.told.Set(p.now)
		if !p.idled {
			p.tellIn(perfIdle)
		}
	})
}

// stop ends with the window.
func (p *perfMonitor) stop() {
	if p != nil {
		p.on, p.cancel = false, nil
	}
}
