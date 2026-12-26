package ui

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/scene"
)

// filmGPU is a GPU renderer that plays films, and keeps what it was given.
type filmGPU struct {
	testGPU
	films []*scene.Film
}

func (g *filmGPU) PlaysFilms() bool { return true }

func (g *filmGPU) Render(s *scene.Scene) error {
	g.films = append(g.films[:0], s.Films...)
	return g.testGPU.Render(s)
}

// filmWindow draws view in a window playing films, and returns its renderer,
// what draws a frame, and what draws frames until ok holds, failing after a
// few seconds.
func filmWindow(t *testing.T, view func(c *context)) (*filmGPU, *windowHost, func(), func(what string, ok func() bool)) {
	g := &filmGPU{}
	h, _, draw := gpuHost(t, func() (gpuRenderer, error) { return g, nil })
	h.rt = newRuntime(view, h)
	posts := make(chan func(), 64)
	h.conn.Post = func(fn func()) { posts <- fn }
	h.conn.Invalidate = func() { h.rt.changed() }
	frame := func() {
		for len(posts) > 0 {
			(<-posts)()
		}
		draw()
	}
	return g, h, frame, func(what string, ok func() bool) {
		t.Helper()
		for start := time.Now(); !ok(); time.Sleep(10 * time.Millisecond) {
			if time.Since(start) > 8*time.Second {
				t.Fatalf("no %s", what)
			}
			frame()
		}
	}
}

// slidingSquare fills a square that goes across box in ten steps of a second.
func slidingSquare(c *context, x float32, color Color) {
	coreBox(c).Absolute().Left(x).Top(20).Size(100, 10).Draw(func(p *Painter, r Rect) {
		at := p.AnimationLoop(time.Second, 10)
		p.Fill(Rect{X: r.X + float32(at/(100*time.Millisecond))*10, Y: r.Y, W: 10, H: 10}, color, 0)
	})
}

// A drawing that repeats is drawn ahead and played by the window, which then
// draws no frames for it, until what it shows changes.
func TestAnimationLoopPlaysAsAFilm(t *testing.T) {
	red, blue := Hex("#ff0000"), Hex("#0000ff")
	color := red
	g, h, frame, until := filmWindow(t, func(c *context) { slidingSquare(c, 50, color) })
	frame()
	if len(g.films) != 0 {
		t.Fatal("a drawing just begun plays already")
	}
	if !h.rt.repainting && h.rt.repaintAt.IsZero() {
		t.Fatal("a drawing that is not played asks for no frame")
	}
	until("film", func() bool { return len(g.films) == 1 })
	if h.rt.repainting || !h.rt.repaintAt.IsZero() {
		t.Error("the window still draws frames for what plays by itself")
	}
	shows := func(f *scene.Film, want Color) {
		t.Helper()
		if f.Frames != 10 || f.Period != time.Second || !image.Rect(50, 20, 150, 30).In(f.Rect) {
			t.Fatalf("a film of %d frames in %v over %v", f.Frames, f.Period, f.Rect)
		}
		w, _ := f.Size()
		for k := range f.Frames {
			for step := range 10 {
				at := f.Cell(k).Add(image.Pt(50+10*step+5, 25).Sub(f.Rect.Min))
				px := f.Pix[4*(at.Y*w+at.X):][:4]
				lit := px[0] != px[2]
				right := (want == red) == (px[2] > px[0])
				if lit != (step == k) || lit && !right {
					t.Fatalf("frame %d is %v where step %d draws", k, px, step)
				}
			}
		}
	}
	shows(g.films[0], red)

	// The view painted anew, showing the same, leaves the film as it is.
	film := g.films[0]
	h.rt.c.Invalidate()
	frame()
	if len(g.films) != 1 || g.films[0] != film {
		t.Fatal("a frame that changed nothing took the film away")
	}
	// Showing something else, it has none until it has kept still.
	color = blue
	time.Sleep(wholeGap)
	h.rt.c.Invalidate()
	frame()
	if len(g.films) != 0 {
		t.Fatal("the film shows what the view no longer does")
	}
	until("film of the new color", func() bool { return len(g.films) == 1 })
	shows(g.films[0], blue)
}

// A drawing that begins while another plays is painted until it has a film of
// its own: the window is never given a film that is not there.
func TestAnimationLoopBeginsWhileAnotherPlays(t *testing.T) {
	second := false
	g, h, frame, until := filmWindow(t, func(c *context) {
		slidingSquare(c, 20, Hex("#ff0000"))
		if second {
			coreBox(c).Absolute().Left(20).Top(80).Size(100, 10).Draw(func(p *Painter, r Rect) {
				at := p.AnimationLoop(time.Second, 10)
				p.Fill(Rect{X: r.X + float32(at/(100*time.Millisecond))*10, Y: r.Y, W: 10, H: 10}, Hex("#0000ff"), 0)
			})
		}
	})
	until("film", func() bool { return len(g.films) == 1 })
	first := g.films[0]
	second = true
	h.rt.c.Invalidate()
	frame()
	if len(g.films) != 1 || g.films[0] != first {
		t.Fatalf("the window plays %v once another drawing begins, not the first film alone", g.films)
	}
	until("film of each", func() bool { return len(g.films) == 2 })
	if g.films[0] == nil || g.films[1] == nil || g.films[0] == g.films[1] {
		t.Fatalf("two drawings play %v", g.films)
	}
}

// What reaches into another moving drawing is not played: a film would hold
// that one still.
func TestCrowdedLoopsKeepPainting(t *testing.T) {
	g, h, frame, _ := filmWindow(t, func(c *context) {
		slidingSquare(c, 20, Hex("#ff0000"))
		slidingSquare(c, 90, Hex("#0000ff"))
	})
	for start := time.Now(); time.Since(start) < filmAfter+300*time.Millisecond; time.Sleep(20 * time.Millisecond) {
		frame()
		if len(g.films) != 0 {
			t.Fatal("two drawings over each other play apart")
		}
		if !h.rt.repainting && h.rt.repaintAt.IsZero() {
			t.Fatal("a drawing that is not played asks for no frame")
		}
	}
}

// A light running over a drawing is played over the drawing unlit, however the
// view is painted meanwhile, and the drawing always shows its light: painted, or
// played.
func TestAnimationSweepPlaysAsALight(t *testing.T) {
	gray, warm, red := Hex("#808080"), Hex("#ffc000"), Hex("#ff0000")
	base, x := gray, float32(50)
	painted := -2 // what the last frame painted: -1 the light, 0 what is under it
	g, h, frame, until := filmWindow(t, func(c *context) {
		coreBox(c).Absolute().Left(x).Top(20).Size(100, 10).Draw(func(p *Painter, r Rect) {
			at, layer := p.AnimationSweep(time.Second, 60, r.X-10, r.X+r.W+10, 20, []float32{0, 1, 0}, []float32{0, 0.5, 0})
			if !p.rt.films.drawing {
				painted = layer
			}
			color := base
			switch layer {
			case -1:
				p.Fill(r, base, 0)
				p.Fill(Rect{X: at - 10, Y: r.Y, W: 20, H: r.H}, red, 0)
				return
			case 1:
				color = warm
			case 2:
				color = red
			}
			// Only the left half changes.
			p.Fill(r, base, 0)
			p.Fill(Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, color, 0)
		})
	})
	lit := func() {
		t.Helper()
		if plays := len(g.films) == 1; plays != (painted == 0) {
			t.Fatalf("the window painted layer %d with %d films", painted, len(g.films))
		}
	}
	shows := func(left float32) {
		t.Helper()
		f := g.films[0]
		if len(f.Sweeps) != 2 || f.Period != time.Second || f.Pix != nil {
			t.Fatalf("a film of %d lights over %v", len(f.Sweeps), f.Period)
		}
		at := float32(f.Rect.Min.X)
		if f.From+at != left-10 || f.To+at != left+110 || f.Reach != 20 {
			t.Fatalf("the light goes from %v to %v and reaches %v", f.From+at, f.To+at, f.Reach)
		}
		if l := f.Sweeps[1].Light; len(l) != 3 || l[0] != 0 || l[1] != 128 || l[2] != 0 {
			t.Fatalf("the second light is %v", l)
		}
		for k, want := range [][3]byte{{0, 0xc0, 0xff}, {0, 0, 0xff}} {
			for _, half := range []int{0, 1} {
				px := f.Sweeps[k].Pix[4*((25-f.Rect.Min.Y)*f.Rect.Dx()+int(left)+25+50*half-f.Rect.Min.X):][:4]
				if half == 0 && ([3]byte(px[:3]) != want || px[3] != 255) || half == 1 && px[3] != 0 {
					t.Fatalf("light %d, half %d: %v", k, half, px)
				}
			}
		}
	}
	frame()
	lit()
	until("light played", func() bool { lit(); return len(g.films) == 1 })
	shows(50)
	if h.rt.repainting || !h.rt.repaintAt.IsZero() {
		t.Error("the window still draws frames for a light that plays by itself")
	}
	film := g.films[0]
	for _, change := range []func(){func() {}, func() { x = 60 }, func() { base = Hex("#707070") }} {
		time.Sleep(wholeGap)
		change()
		h.rt.c.Invalidate()
		frame()
		lit()
		if len(g.films) != 1 {
			t.Fatal("a change took the light away")
		}
		shows(x)
		if same := g.films[0] == film; same != (x == 50) {
			t.Errorf("the light at %v is the one before: %v", x, same)
		}
		film = g.films[0]
	}
	// Moving with every frame, as in a scroll, it is painted.
	for range 6 {
		x++
		h.rt.c.Invalidate()
		frame()
		lit()
	}
	if len(g.films) != 0 {
		t.Error("a light that moves with the view is made anew for each frame")
	}
	until("light played again", func() bool { lit(); return len(g.films) == 1 })
	shows(x)
}

// A loop of long steps waits for each, and is where the clock is.
func TestAnimationLoopWaitsForItsSteps(t *testing.T) {
	var at time.Duration
	paints := 0
	tt := NewTesterWith(func(c *Context) {
		Box(c).Size(10, 10).Draw(func(p *Painter, r Rect) {
			at, paints = p.AnimationLoop(time.Second, 8), paints+1
		})
	}, 50, 50, TesterOptions{Now: time.Unix(100, 0)})
	if at != 0 {
		t.Fatalf("it starts at %v", at)
	}
	before := paints
	for k := 1; k <= 9; k++ {
		tt.Advance(125 * time.Millisecond)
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
