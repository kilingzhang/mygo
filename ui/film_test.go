package ui

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// filmGPU is a GPU renderer that plays films, and keeps what it was given.
type filmGPU struct {
	testGPU
	off         bool
	films       []*scene.Film
	scale, zoom float32
}

func (g *filmGPU) PlaysFilms() bool { return !g.off }

func (g *filmGPU) Render(s *scene.Scene) error {
	g.films = append(g.films[:0], s.Films...)
	g.scale, g.zoom = s.Scale, s.Zoom
	return g.testGPU.Render(s)
}

// filmWindow is a window playing films, whose time the test moves.
type filmWindow struct {
	*filmGPU
	t   *testing.T
	h   *windowHost
	now time.Time
}

func newFilmWindow(t *testing.T, view func()) *filmWindow {
	w := &filmWindow{filmGPU: &filmGPU{}, t: t, now: time.Now()}
	h, _, first := windowGPUHost(t, func() {
		Box().Style(style.Width(200), style.Height(100), style.Background(style.Hex("#ffffff"))).Children(view)
	}, func() (gpuRenderer, error) { return w.filmGPU, nil })
	w.h = h
	h.clock = func() time.Time { return w.now }
	first()
	w.now = h.e.now
	w.frame()
	return w
}

// frame draws a frame a display's refresh after the last, painting what
// asked for one and what changed.
func (w *filmWindow) frame() {
	w.now = w.now.Add(16 * time.Millisecond)
	e := w.h.e
	if rt, _ := e.repaints.(*repaintTimers); rt != nil {
		for id, r := range rt.due {
			if !r.at.After(w.now) {
				r.cancel()
				delete(rt.due, id)
				e.mark(id, dirtyPaint)
			}
		}
	}
	w.h.size()
	w.h.framing = true
	e.frame(w.now)
	w.h.framing = false
}

// asks reports whether a drawing has the window draw frames.
func (w *filmWindow) asks() bool {
	rt, _ := w.h.e.repaints.(*repaintTimers)
	return len(w.h.e.again) > 0 || rt != nil && len(rt.due) > 0
}

func (w *filmWindow) until(what string, ok func() bool) {
	w.t.Helper()
	for range 400 {
		if ok() {
			return
		}
		w.frame()
	}
	w.t.Fatalf("no %s", what)
}

// rests has the window draw the frames still asked for.
func (w *filmWindow) rests() {
	w.t.Helper()
	w.until("rest", func() bool { return !w.asks() && !w.h.e.dirty() })
}

// slidingSquare fills a square that goes across a box in ten steps of a second.
func slidingSquare(x func() float32, y float32, color func() style.Color) {
	Box().Style(style.Dynamic(func() style.Attr {
		return style.Of(style.Position(style.Absolute), style.Left(x()), style.Top(y), style.Width(100), style.Height(10))
	})).Draw(func(p *Painter, r Rect) {
		at := p.AnimationLoop(time.Second, 10)
		p.Fill(Rect{X: r.X + float32(at/(100*time.Millisecond))*10, Y: r.Y, W: 10, H: 10}, color(), 0)
	})
}

func still[T any](v T) func() T { return func() T { return v } }

// A drawing that repeats is drawn ahead and played by the window, which then
// draws no frames for it, until what it shows changes.
func TestAnimationLoopPlaysAsAFilm(t *testing.T) {
	red, blue := style.Hex("#ff0000"), style.Hex("#0000ff")
	var color *Signal[style.Color]
	var x *Signal[float32]
	w := newFilmWindow(t, func() {
		color, x = NewSignal(red), NewSignal(float32(50))
		slidingSquare(x.Get, 20, color.Get)
	})
	if w.frame(); len(w.films) != 0 {
		t.Fatal("a drawing just begun plays already")
	}
	if !w.asks() {
		t.Fatal("a drawing that is not played asks for no frame")
	}
	w.until("film", func() bool { return len(w.films) == 1 })
	shows := func(want style.Color, left int) {
		t.Helper()
		f := w.films[0]
		if f.Frames != 10 || f.Period != time.Second || !image.Rect(left, 20, left+100, 30).In(f.Rect) {
			t.Fatalf("a film of %d frames in %v over %v", f.Frames, f.Period, f.Rect)
		}
		width, _ := f.Size()
		for k := range f.Frames {
			for step := range 10 {
				at := f.Cell(k).Add(image.Pt(left+10*step+5, 25).Sub(f.Rect.Min))
				px := f.Pix[4*(at.Y*width+at.X):][:4]
				lit := px[0] != px[2]
				right := (want == red) == (px[2] > px[0])
				if lit != (step == k) || lit && !right {
					t.Fatalf("frame %d is %v where step %d draws", k, px, step)
				}
			}
		}
	}
	shows(red, 50)
	w.rests()
	frames := w.frames
	for range 100 {
		w.frame()
	}
	if w.frames != frames {
		t.Errorf("the window drew %d frames for what plays by itself", w.frames-frames)
	}

	// Painted anew, showing the same, it leaves the film as it is.
	film := w.films[0]
	w.h.e.markAll(dirtyPaint)
	w.frame()
	if len(w.films) != 1 || w.films[0] != film {
		t.Fatal("a frame that changed nothing took the film away")
	}
	// Showing something else, it has none until it has kept still.
	color.Set(blue)
	w.h.e.markAll(dirtyPaint)
	w.until("frame without a film", func() bool { return len(w.films) == 0 })
	if !w.asks() {
		t.Fatal("the drawing does not go on without its film")
	}
	w.until("film of the new color", func() bool { return len(w.films) == 1 })
	shows(blue, 50)
	// Once the system plays none, the window draws it again.
	w.rests()
	w.off = true
	w.h.e.markAll(dirtyPaint)
	w.frame()
	w.frame()
	if len(w.films) != 0 || !w.asks() {
		t.Fatalf("%d films play where none can, and the drawing goes on: %v", len(w.films), w.asks())
	}
}

// What changes around a drawing, under it or over it, changes what its film
// shows; what changes beside it does not.
func TestAFilmShowsWhatIsAround(t *testing.T) {
	var under, beside *Signal[style.Color]
	var over *Signal[bool]
	w := newFilmWindow(t, func() {
		under, beside, over = NewSignal(style.Hex("#eeeeee")), NewSignal(style.Hex("#00ff00")), NewSignal(false)
		at := func(x, y, w, h float32) style.Attr {
			return style.Of(style.Position(style.Absolute), style.Left(x), style.Top(y), style.Width(w), style.Height(h))
		}
		Box().Style(at(40, 10, 60, 30), style.Dynamic(func() style.Attr { return style.Background(under.Get()) }))
		Box().Style(at(0, 60, 200, 30), style.Dynamic(func() style.Attr { return style.Background(beside.Get()) }))
		slidingSquare(still(float32(50)), 20, still(style.Hex("#ff0000")))
		Show(over.Get, func() {
			Box().Style(at(120, 0, 20, 50), style.Background(style.Hex("#0000ff")))
		})
	})
	pixel := func(x, y int) [3]byte {
		f := w.films[0]
		width, _ := f.Size()
		at := image.Pt(x, y).Sub(f.Rect.Min)
		return [3]byte(f.Pix[4*(at.Y*width+at.X):][:3])
	}
	plays := func() bool { return len(w.films) == 1 }
	w.until("film", plays)
	if got := pixel(95, 25); got != [3]byte{0xee, 0xee, 0xee} {
		t.Fatalf("under it lies %x", got)
	}
	w.rests()
	film := w.films[0]
	beside.Set(style.Hex("#ff00ff"))
	if w.frame(); !plays() || w.films[0] != film {
		t.Fatal("a change beside the film took it away")
	}
	under.Set(style.Hex("#cccccc"))
	w.until("frame without a film", func() bool { return !plays() })
	w.until("film over the new color", plays)
	if got := pixel(95, 25); got != [3]byte{0xcc, 0xcc, 0xcc} {
		t.Fatalf("under it lies %x", got)
	}
	over.Set(true)
	w.until("frame without a film", func() bool { return !plays() })
	w.until("film under what came over it", plays)
	if got := pixel(125, 25); got != [3]byte{0xff, 0, 0} {
		t.Fatalf("over it lies %x", got)
	}
}

// A drawing is found also where its box paints what a group in it holds by
// itself, as siblings with an order of their own.
func TestAFilmAmongOrderedSiblings(t *testing.T) {
	w := newFilmWindow(t, func() {
		Box().Style(style.ZIndex(1), style.Position(style.Absolute), style.Left(float32(0)), style.Top(float32(60)), style.Width(20), style.Height(20), style.Background(style.Hex("#00ff00")))
		Show(still(true), func() {
			Show(still(true), func() { slidingSquare(still(float32(20)), 20, still(style.Hex("#ff0000"))) })
		})
	})
	w.until("film", func() bool { return len(w.films) == 1 })
	if !image.Rect(20, 20, 120, 30).In(w.films[0].Rect) {
		t.Fatalf("the film is over %v", w.films[0].Rect)
	}
}

// A drawing that reaches farther out at a later step, found out while its steps
// are drawn over several frames, is drawn again with room for it.
func TestAFilmGrowsWithItsSteps(t *testing.T) {
	w := newFilmWindow(t, func() {
		Box().Style(style.Position(style.Absolute), style.Left(float32(50)), style.Top(float32(50)), style.Width(10), style.Height(10)).Draw(func(p *Painter, r Rect) {
			k := int(p.AnimationLoop(time.Second, 30) * 30 / time.Second)
			if filmsOf(p.e).drawing && k%5 == 4 {
				time.Sleep(filmSlice) // the rest in the next frame
			}
			p.Fill(Rect{X: r.X, Y: r.Y - float32(k), W: r.W, H: r.H}, style.Hex("#ff0000"), 0)
		})
	})
	frames := 0
	w.until("film", func() bool { frames++; return len(w.films) == 1 })
	if !image.Rect(50, 21, 60, 60).In(w.films[0].Rect) {
		t.Errorf("the film is over %v", w.films[0].Rect)
	}
	if frames > 60 {
		t.Errorf("it took %d frames", frames)
	}
}

// What reaches into another moving drawing is not played: a film would hold
// that one still.
func TestCrowdedLoopsKeepPainting(t *testing.T) {
	w := newFilmWindow(t, func() {
		slidingSquare(still(float32(20)), 20, still(style.Hex("#ff0000")))
		slidingSquare(still(float32(90)), 20, still(style.Hex("#0000ff")))
	})
	for range 100 {
		w.frame()
		if len(w.films) != 0 {
			t.Fatal("two drawings over each other play apart")
		}
		if !w.asks() {
			t.Fatal("a drawing that is not played asks for no frame")
		}
	}
}

// Drawings apart each have a film, also one that begins while another plays.
func TestAnimationLoopBeginsWhileAnotherPlays(t *testing.T) {
	var second *Signal[bool]
	w := newFilmWindow(t, func() {
		second = NewSignal(false)
		slidingSquare(still(float32(20)), 20, still(style.Hex("#ff0000")))
		Show(second.Get, func() { slidingSquare(still(float32(20)), 80, still(style.Hex("#0000ff"))) })
	})
	w.until("film", func() bool { return len(w.films) == 1 })
	w.rests()
	first := w.films[0]
	second.Set(true)
	if w.frame(); len(w.films) != 1 || w.films[0] != first {
		t.Fatalf("the window plays %v once another drawing begins, not the first film alone", w.films)
	}
	w.until("film of each", func() bool { return len(w.films) == 2 })
	second.Set(false)
	if w.frame(); len(w.films) != 1 || w.films[0] != first {
		t.Fatalf("the window plays %v once the second is gone", w.films)
	}
}

// A light running over a drawing is played over the drawing unlit, and the
// drawing always shows its light: painted, or played.
func TestAnimationSweepPlaysAsALight(t *testing.T) {
	gray, warm, red := style.Hex("#808080"), style.Hex("#ffc000"), style.Hex("#ff0000")
	var base *Signal[style.Color]
	var scroll *ScrollState
	painted := -2 // what the last frame painted: -1 the light, 0 what is under it
	w := newFilmWindow(t, func() {
		base = NewSignal(gray)
		scroll = NewScrollState()
		Box().Style(style.Width(200), style.Height(100), style.Overflow(style.Scroll)).TrackScroll(scroll).Children(func() {
			Box().Style(style.Height(1000), style.NoShrink(true), style.PaddingTop(60), style.PaddingLeft(50)).Children(func() {
				Box().Style(style.Width(100), style.Height(10)).Draw(func(p *Painter, r Rect) {
					color := base.Get()
					at, layer := p.AnimationSweep(time.Second, 60, r.X-10, r.X+r.W+10, 20, []float32{0, 1, 0}, []float32{0, 0.5, 0})
					if !filmsOf(p.e).drawing {
						painted = layer
					}
					switch layer {
					case -1:
						p.Fill(r, color, 0)
						p.Fill(Rect{X: at - 10, Y: r.Y, W: 20, H: r.H}, red, 0)
						return
					case 1:
						color = warm
					case 2:
						color = red
					}
					// Only the left half changes.
					p.Fill(r, base.Get(), 0)
					p.Fill(Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, color, 0)
				})
			})
		})
	})
	y := 60
	plays := func() bool { return len(w.films) == 1 }
	shows := func() {
		t.Helper()
		f := w.films[0]
		if len(f.Sweeps) != 2 || f.Period != time.Second || f.Pix != nil {
			t.Fatalf("a film of %d lights over %v", len(f.Sweeps), f.Period)
		}
		if at := float32(f.Rect.Min.X); f.From+at != 40 || f.To+at != 160 || f.Reach != 20 {
			t.Fatalf("the light goes from %v to %v and reaches %v", f.From+at, f.To+at, f.Reach)
		}
		if l := f.Sweeps[1].Light; len(l) != 3 || l[0] != 0 || l[1] != 128 || l[2] != 0 {
			t.Fatalf("the second light is %v", l)
		}
		if !image.Rect(50, y, 150, y+10).In(f.Rect) {
			t.Fatalf("the light is over %v, not %d down", f.Rect, y)
		}
		for k, want := range [][3]byte{{0, 0xc0, 0xff}, {0, 0, 0xff}} {
			for half := range 2 {
				px := f.Sweeps[k].Pix[4*((y+5-f.Rect.Min.Y)*f.Rect.Dx()+75+50*half-f.Rect.Min.X):][:4]
				if half == 0 && ([3]byte(px[:3]) != want || px[3] != 255) || half == 1 && px[3] != 0 {
					t.Fatalf("light %d, half %d: %v", k, half, px)
				}
			}
		}
	}
	if painted != -1 {
		t.Fatalf("it paints %d at first", painted)
	}
	w.until("light played", plays)
	if painted != 0 {
		t.Fatalf("the light plays over layer %d", painted)
	}
	shows()
	w.rests()
	film := w.films[0]
	w.h.e.markAll(dirtyPaint)
	if w.frame(); !plays() || w.films[0] != film || painted != 0 {
		t.Fatal("a frame that changed nothing took the light away")
	}
	// Scrolled once, it moves along without painting.
	painted = -2
	scroll.ScrollTo(0, 7)
	y -= 7
	if w.frame(); !plays() || !w.films[0].Plays(film) || painted != -2 {
		t.Fatalf("moved with what is around it, %d lights play, painted %d", len(w.films), painted)
	}
	shows()
	// Of another color, it is painted with its light until it plays again.
	base.Set(style.Hex("#707070"))
	w.h.e.markAll(dirtyPaint)
	w.until("frame without a film", func() bool { return !plays() })
	if painted != -1 {
		t.Fatalf("without its light played, it paints %d", painted)
	}
	w.until("light played again", plays)
	shows()
	// Scrolling on and on, it is painted.
	w.rests()
	for range 6 {
		y--
		scroll.ScrollTo(0, float32(60-y))
		w.frame()
	}
	if plays() || painted != -1 {
		t.Errorf("in a scroll, %d lights play and it paints %d", len(w.films), painted)
	}
	w.until("light played after the scroll", plays)
	shows()
}

// A loop of long steps waits for each, and is where the clock is.
func TestAnimationLoopWaitsForItsSteps(t *testing.T) {
	var at time.Duration
	paints := 0
	tt := NewTesterWith(func() {
		Box().Style(style.Width(10), style.Height(10)).Draw(func(p *Painter, r Rect) {
			at, paints = p.AnimationLoop(time.Second, 8), paints+1
		})
	}, 50, 50, TesterOptions{Now: time.Unix(100, 0)})
	if at != 0 {
		t.Fatalf("it starts at %v", at)
	}
	before := paints
	for k := 1; k <= 9; k++ {
		tt.Advance(109 * time.Millisecond) // and the 16 ms of its last frame
		if want := time.Duration(k%8) * 125 * time.Millisecond; at != want {
			t.Fatalf("step %d is at %v, not %v", k, at, want)
		}
	}
	if n := paints - before; n != 9 {
		t.Errorf("9 steps took %d paints", n)
	}
}

func TestLoopSteps(t *testing.T) {
	for _, l := range []loopAsk{{period: time.Second, steps: 120}, {period: 1333 * time.Millisecond, steps: 40}, {period: 20480 * time.Millisecond, steps: 621}, {period: time.Second, steps: 7}} {
		for k := range l.steps {
			if got := l.step(l.at(k)); got != k {
				t.Fatalf("%v: step %d starts in step %d", l, k, got)
			}
			if got := l.step(l.at(k+1) - 1); got != k {
				t.Fatalf("%v: step %d ends in step %d", l, k, got)
			}
		}
	}
}
