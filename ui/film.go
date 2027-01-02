package ui

import (
	"bytes"
	"hash/maphash"
	"image"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/scene"
)

// Films. A drawing that repeats, as the light running over the label of what
// works, costs a frame for each of its steps, however small: the app wakes,
// paints, draws the pixels and hands them to the system, sixty times a second
// for as long as the work goes on. Where the system can play such a drawing
// by itself (filmHost), the window draws one period of it ahead, a few steps
// with each frame it draws anyway, gives it that (scene.Film) and asks for no
// more frames for it. A film holds the finished pixels, what lies under and
// over the drawing included: once any of that changes it is taken away, and
// drawn anew after things have kept still for a while. One whose drawing
// moved together with all of that moves along.

const (
	// filmAfter is how long a drawing repeats in place before it is filmed,
	// and sweepAfter that of a sweep, whose film is a few pictures.
	filmAfter  = 500 * time.Millisecond
	sweepAfter = 100 * time.Millisecond
	// filmRest is how long one that cannot be filmed is left alone.
	filmRest = 5 * time.Second
	// filmSlice is how much of a frame drawing steps ahead takes.
	filmSlice = 1500 * time.Microsecond
	// maxFilm is how many bytes a film takes at most.
	maxFilm = 8 << 20
	// filmHigh is how high the image of a film is before its frames stand
	// in several columns, for the GPUs that draw it.
	filmHigh = 8192
	// A film moving filmMoves times, filmGap after the other at most, as in
	// a scroll, is taken away: each move has the frame wait for the system.
	filmGap   = 60 * time.Millisecond
	filmMoves = 3
	// loopWaits is how long a step of a loop is for the window to wait for
	// the next one, rather than draw at the rate of the steps, whose frames
	// would come now early, now late.
	loopWaits = 25 * time.Millisecond
)

// filmHost is a host whose window can play films.
type filmHost interface{ playsFilms() bool }

// filmer has the system play drawings that repeat, a *films: nil until one
// asks, so that apps without any link none of it.
type filmer interface {
	// draw has an element's drawing paint, whose ops start from start.
	draw(p *Painter, id nodeID, over bool, start int32, fn func(*Painter, Rect), box Rect)
	// settle goes on with the films of the frame s, painted into drawn,
	// before it is presented.
	settle(s, drawn *scene.Scene)
	// lost tells that the host no longer plays what it was given.
	lost()
}

// AnimationLoop asks for the element whose Draw function paints to be painted
// again, for a drawing that repeats every period, fps steps a second: a
// spinner, or a light running over a label. It returns where in the period
// the drawing is, which counts from where the wall clock is at a whole number
// of periods, so that drawings of one period move together.
//
// What the drawing paints is to follow from that alone, not from Now: where
// the system can play a drawing by itself (macOS), the window draws a period
// of it ahead, and then paints nothing for it, however long it goes on. Such
// a drawing paints within the element or close around it, and asks for no
// other frames.
func (p *Painter) AnimationLoop(period time.Duration, fps float32) time.Duration {
	if period <= 0 || fps <= 0 {
		return 0
	}
	loop := loopAsk{period: period, steps: max(1, int(math.Round(period.Seconds()*float64(fps))))}
	fs := filmsOf(p.e)
	if fs.drawing {
		return fs.step
	}
	at := loop.now(p.Now())
	waits := loop.at(1) >= loopWaits
	if waits {
		k := loop.step(at)
		next := loop.at(k+1) - at
		at = loop.at(k)
		if !fs.ask(p, loop, sweepAsk{}) {
			p.askQuietly(func() { p.RepaintAfter(next) })
		}
	} else if !fs.ask(p, loop, sweepAsk{}) {
		p.askQuietly(func() { p.AnimationFrameRate(fps) })
	}
	return at
}

// AnimationSweep asks for the element whose Draw function paints to be painted
// again, for a light that runs over a drawing, as one over the label of what
// works: its middle goes from from to to in a period, then starts over, fps
// steps a second. The light is made of layers, each changing the drawing
// further, as one adding a glow around a text and one turning its color; a
// layer is how strongly it shows, 0 to 1, at points evenly apart from reach
// left of the middle to reach right.
//
// It returns where the middle of the light is, and what to paint: with layer
// less than 0, the drawing as it is with the light there; else the whole
// drawing as if the first layer layers were fully in everywhere, none for 0,
// without a light. The latter is for the system to play the light by itself
// (macOS), as with AnimationLoop, whose rules hold here too; unlike a loop's,
// what it keeps for that is small, however large the drawing.
func (p *Painter) AnimationSweep(period time.Duration, fps, from, to, reach float32, layers ...[]float32) (x float32, layer int) {
	if period <= 0 || fps <= 0 {
		return from, 0
	}
	loop := loopAsk{period, 1 + len(layers), true}
	fs := filmsOf(p.e)
	if fs.drawing {
		return from, fs.k
	}
	x = from + (to-from)*float32(loop.now(p.Now()).Seconds()/period.Seconds())
	light := sweepAsk{layers: layers}
	a := p.xf.Bounds(scene.Rect{X: from * p.scale, W: reach * p.scale})
	b := p.xf.Bounds(scene.Rect{X: to * p.scale})
	light.from, light.to, light.reach = a.X, b.X, a.W
	if fs.ask(p, loop, light) {
		return x, 0
	}
	p.askQuietly(func() { p.AnimationFrameRate(fps) })
	return x, -1
}

// askQuietly has fn ask for a frame that a loop needs, which films tell from
// those its drawing asks for besides.
func (p *Painter) askQuietly(fn func()) {
	asks := p.e.drawAsks
	fn()
	p.e.drawAsks = asks
}

// custom has an element's drawing fn paint box, whose ops start from start.
func (p *Painter) custom(id nodeID, over bool, start int32, fn func(*Painter, Rect), box Rect) {
	if p.e.films != nil && !p.copying {
		p.e.films.draw(p, id, over, start, fn, box)
		return
	}
	fn(p, box)
}

// loopAsk is the loop a drawing asked to go on (Painter.AnimationLoop).
type loopAsk struct {
	period time.Duration
	steps  int
	// sweep tells that the steps are not moments of it, but the drawing
	// under the light, and lit by each of its layers (Painter.AnimationSweep).
	sweep bool
}

// at returns where in the loop step k is.
func (l loopAsk) at(k int) time.Duration { return l.period * time.Duration(k) / time.Duration(l.steps) }

// now returns where in the loop the clock is.
func (l loopAsk) now(now time.Time) time.Duration {
	at := time.Duration(now.UnixNano() % int64(l.period))
	if at < 0 {
		at += l.period
	}
	return at
}

// step returns the step the loop is in at at.
func (l loopAsk) step(at time.Duration) int {
	k := int(at * time.Duration(l.steps) / l.period)
	if l.at(k+1) <= at {
		k++ // at rounds down
	}
	return k
}

// sweepAsk is the light of a sweep, in pixels of the window.
type sweepAsk struct {
	from, to, reach float32
	layers          [][]float32
}

func (a *sweepAsk) same(b *sweepAsk) bool {
	return a.from == b.from && a.to == b.to && a.reach == b.reach && slices.EqualFunc(a.layers, b.layers, slices.Equal[[]float32])
}

// films are the films of a window.
type films struct {
	e     *engine
	parts []*filmPart
	// part is the one painting, nil for a drawing that asked for no loop
	// yet; loop and light are what it asked for, rested that it painted
	// what the system runs a light over, and mixed that it asked for more
	// than one loop.
	part          *filmPart
	loop          loopAsk
	light         sweepAsk
	rested, mixed bool
	// drawing tells that a drawing paints for its film rather than for the
	// window, at step, the k-th.
	drawing bool
	step    time.Duration
	k       int
	// all finds where the ops of the window's scene draw, one where those
	// of a film's frame do, which cut holds what lies around of.
	all, one scene.Differ
	cut, now scene.Scene
	patch    raster.Patch
	// clips are the clips around what sign looks at.
	clips []filmClip
}

// filmPart is a drawing that asked for a loop, and what is drawn of its film.
type filmPart struct {
	id    nodeID
	gen   uint32
	over  bool
	loop  loopAsk
	light sweepAsk
	// fn is the drawing, box what it paints and painter the painter it did
	// with, in theme; start is where its ops start from its element's, and
	// ops how many they are.
	fn         func(*Painter, Rect)
	box        Rect
	painter    Painter
	theme      *Theme
	start, ops int32
	// into is the scene it painted into last. alone tells that it asked for
	// nothing but its loop, and rested that it painted what a light runs over.
	into          *scene.Scene
	alone, rested bool
	// since is when it started to repeat in place, px and py where it was
	// in the last frame, moved when it last moved and moves how many times
	// in a row.
	since  time.Time
	px, py float32
	moved  time.Time
	moves  int
	// rect is what the film covers, as the first seen steps of it told, sign
	// what lies around the drawing there, pix the frames drawn, done how
	// many, and film what the scene plays once all are.
	rect image.Rectangle
	seen int
	sign uint64
	cols int
	pix  []byte
	done int
	film *scene.Film
	// scale is that of the scene film was drawn for.
	scale float32
}

// filmsOf returns the films of e.
func filmsOf(e *engine) *films {
	fs, _ := e.films.(*films)
	if fs == nil {
		fs = &films{e: e}
		e.films = fs
	}
	return fs
}

// ask notes the loop the drawing painting asks for, and reports whether the
// system plays it.
func (fs *films) ask(p *Painter, loop loopAsk, light sweepAsk) bool {
	fs.mixed = fs.mixed || fs.loop.steps > 0
	fs.loop, fs.light = loop, light
	f := fs.part
	if f == nil || p.copying || f.film == nil || f.loop != loop || !f.light.same(&light) {
		return false
	}
	fs.rested = true
	return true
}

func (fs *films) draw(p *Painter, id nodeID, over bool, start int32, fn func(*Painter, Rect), box Rect) {
	e := fs.e
	if fs.drawing || !fs.plays() {
		fn(p, box)
		return
	}
	gen := e.n(id).gen
	k := slices.IndexFunc(fs.parts, func(f *filmPart) bool { return f.id == id && f.gen == gen && f.over == over })
	fs.part, fs.loop, fs.light, fs.rested, fs.mixed = nil, loopAsk{}, sweepAsk{}, false, false
	if k >= 0 {
		fs.part = fs.parts[k]
	}
	asks, from := e.drawAsks, len(p.s.Ops)
	fn(p, box)
	f := fs.part
	fs.part = nil
	if fs.loop.steps == 0 {
		if f != nil {
			fs.parts = slices.Delete(fs.parts, k, k+1)
		}
		return
	}
	if f == nil {
		f = &filmPart{id: id, gen: gen, over: over, since: p.Now(), px: box.X, py: box.Y}
		fs.parts = append(fs.parts, f)
	}
	if f.loop != fs.loop || !f.light.same(&fs.light) {
		f.again(p.Now())
		f.loop, f.light = fs.loop, fs.light
	}
	under, holes := append(f.painter.under[:0], p.under...), append(f.painter.holes[:0], p.holes...)
	f.painter = *p
	f.painter.under, f.painter.holes, f.painter.prev = under, holes, nil
	f.fn, f.box, f.theme, f.into = fn, box, e.theme, p.s
	f.start, f.ops = int32(from)-start, int32(len(p.s.Ops)-from)
	f.alone, f.rested = !fs.mixed && e.drawAsks == asks, fs.rested
}

// plays reports whether the host plays films.
func (fs *films) plays() bool {
	h, ok := fs.e.host.(filmHost)
	return ok && h.playsFilms()
}

func (fs *films) lost() {
	for _, f := range fs.parts {
		fs.repaint(f)
	}
	fs.parts = nil
}

// repaint has f's element, which paints nothing by itself while its film is
// there, paint in the next frame.
func (fs *films) repaint(f *filmPart) {
	if f.film != nil && fs.e.alive(f.id, f.gen) {
		fs.e.mark(f.id, dirtyPaint)
	}
}

// again has f drawn anew once it has kept still for a while from now.
func (f *filmPart) again(now time.Time) {
	f.since, f.rect, f.seen, f.done, f.film, f.pix = now, image.Rectangle{}, 0, 0, nil, nil
}

func (fs *films) settle(s, drawn *scene.Scene) {
	clear(s.Films)
	s.Films = s.Films[:0]
	if len(fs.parts) == 0 {
		return
	}
	if !fs.plays() {
		fs.lost()
		return
	}
	fs.all.Reach = 1
	fs.all.Diff(s)
	bounds, now := fs.all.Bounds(), (&Painter{e: fs.e}).Now()
	fs.parts = slices.DeleteFunc(fs.parts, func(f *filmPart) bool { return !fs.goOn(f, s, drawn, bounds, now) })
	fs.all.Remember(s)
	if !slices.ContainsFunc(fs.parts, func(f *filmPart) bool { return f.seen > 0 && f.film == nil }) {
		fs.patch.Release()
		fs.now, fs.cut = scene.Scene{}, scene.Scene{}
	}
}

// goOn goes on with f in the frame s, and reports false once it is not there.
func (fs *films) goOn(f *filmPart, s, drawn *scene.Scene, bounds []image.Rectangle, now time.Time) bool {
	at, ok := fs.find(f)
	if !ok || at < 0 || int(at+f.ops) > len(s.Ops) {
		fs.repaint(f)
		return false
	}
	n := fs.e.n(f.id)
	// Painted in this frame, it may paint otherwise than its film does.
	fresh := f.into != nil
	if fresh && f.into != drawn || !f.alone {
		f.into = nil
		fs.repaint(f)
		f.again(now)
		return true // in a layer, or moving by itself too
	}
	f.into = nil
	dx, dy := (n.px-f.px)*s.Scale, (n.py-f.py)*s.Scale
	shift := image.Pt(int(round(dx)), int(round(dy)))
	whole := steady(dx) == round(dx) && steady(dy) == round(dy)
	moved := n.px != f.px || n.py != f.py
	f.px, f.py = n.px, n.py
	if moved {
		if f.moves++; now.Sub(f.moved) > filmGap {
			f.moves = 1
		}
		f.moved = now
	}
	if f.done == 0 {
		if moved {
			f.again(now)
		}
		if now.Sub(f.since) >= f.waits() {
			fs.drawFilm(f, s, at, bounds, now)
		}
		if f.film != nil {
			fs.show(f, s)
		}
		return true
	}
	rect := f.rect.Add(shift)
	sign, clipped, ok := fs.signOf(s, at, f.ops, rect, bounds)
	same := ok && whole && sign == f.sign && (!moved || f.moves < filmMoves)
	if same && fresh && f.done > 0 {
		f.rect = rect
		same = fs.showsFilm(f, s, at, bounds)
		rect = f.rect
	}
	switch {
	case !same:
		if f.film != nil && f.scale == s.Scale && !clipped && whole && (f.rested || !f.loop.sweep) {
			// One frame more, for the drawing to paint itself again.
			s.Films = append(s.Films, f.film.At(rect))
		}
		fs.repaint(f)
		f.again(now)
		return true
	case f.film == nil && moved:
		f.again(now)
	case f.film == nil:
		fs.drawFilm(f, s, at, bounds, now)
	case rect != f.film.Rect:
		f.rect, f.film = rect, f.film.At(rect)
	}
	if f.film != nil {
		fs.show(f, s)
	}
	return true
}

// show has s play the film of f, once its drawing painted what is to lie
// under it.
func (fs *films) show(f *filmPart, s *scene.Scene) {
	if f.loop.sweep && !f.rested {
		fs.repaint(f)
		return
	}
	s.Films = append(s.Films, f.film)
}

// waits is how long f repeats in place before it is filmed.
func (f *filmPart) waits() time.Duration {
	if f.loop.sweep {
		return sweepAfter
	}
	return filmAfter
}

// find returns where the ops of f start in the last scene, false when it is
// not there.
func (fs *films) find(f *filmPart) (at int32, ok bool) {
	e := fs.e
	if !e.alive(f.id, f.gen) || !e.n(f.id).painted {
		return 0, false
	}
	at = f.start
	for id := f.id; id != 0; {
		n := e.n(id)
		if !n.painted || id != f.id && n.paintFlags&paintKids == 0 {
			return 0, false
		}
		at += n.opA
		up := n.parent
		if up != 0 && e.n(up).kind == kindGroup && !e.n(up).painted {
			// A box may paint what its groups hold by itself.
			for up != 0 && e.n(up).kind == kindGroup {
				up = e.n(up).parent
			}
			if up == 0 || !e.paintsFlat(up, id) {
				return 0, false
			}
		}
		id = up
	}
	return at, true
}

// paintsFlat reports whether box paints id, in a group inside it, as if it
// were its child: in an order of its own (ZIndex), or found by where it is.
func (e *engine) paintsFlat(box, id nodeID) bool {
	xe := e.ext[box]
	if xe != nil && xe.zmode {
		return true
	}
	if xe == nil || xe.more.flow == nil || !xe.more.flow.valid {
		return false
	}
	fi := xe.more.flow
	return slices.ContainsFunc(fi.spans[fi.visA:fi.visB], func(s flowSpan) bool { return s.id == id })
}

// drawFilm draws the next steps of f, whose ops start at at, for filmSlice at
// most.
func (fs *films) drawFilm(f *filmPart, s *scene.Scene, at int32, bounds []image.Rectangle, now time.Time) {
	n := fs.e.n(f.id)
	if n.px != f.box.X || n.py != f.box.Y {
		// It moved without painting: where it is, its painter tells once it
		// paints there.
		fs.e.mark(f.id, dirtyPaint)
		return
	}
	start := time.Now()
	late := func(k int) bool { return k > 0 && !f.loop.sweep && time.Since(start) >= filmSlice }
	rest := func() { f.again(now.Add(filmRest)) }
	if f.seen == 0 {
		f.rect = f.area(s, at, bounds)
	}
	for from := f.seen; f.seen < f.loop.steps; f.seen++ {
		// How far out any of its steps draws.
		if late(f.seen - from) {
			return
		}
		fs.cut.Ops = fs.cut.Ops[:0]
		ok := fs.paintStep(f, s, 0, f.seen, func(area image.Rectangle, _ []image.Rectangle) { f.rect = f.rect.Union(area) })
		if !ok || !f.fits() {
			rest()
			return
		}
	}
	if f.done == 0 {
		sign, clipped, ok := fs.signOf(s, at, f.ops, f.rect, bounds)
		if f.rect.Empty() || !f.fits() || !ok || clipped || fs.crowded(f, s, bounds) {
			rest()
			return
		}
		f.sign, f.cols = sign, 1
		if !f.loop.sweep {
			f.cols = (f.loop.steps*f.rect.Dy() + filmHigh - 1) / filmHigh
		}
		w, h := (&scene.Film{Rect: f.rect, Frames: f.loop.steps, Columns: f.cols}).Size()
		f.pix = make([]byte, 4*w*h)
	}
	cut := fs.cutAround(s, at, f.ops, f.rect, bounds)
	film := &scene.Film{Rect: f.rect, Pix: f.pix, Frames: f.loop.steps, Columns: f.cols, Period: f.loop.period}
	for from := f.done; f.done < f.loop.steps; f.done++ {
		if late(f.done - from) {
			return
		}
		pix, stride := fs.filmStep(f, s, cut, f.done)
		if pix == nil {
			rest()
			return
		}
		f.eachRow(film, f.done, stride, func(cell, row []byte) bool { copy(cell, row[:len(cell)]); return true }, pix)
	}
	if !f.opaque(film) {
		rest()
		return
	}
	if f.loop.sweep {
		f.sweeps(film)
	}
	f.film, f.scale = film, s.Scale
}

// fits reports whether the pixels of f take no more room than a film may.
func (f *filmPart) fits() bool {
	n := f.rect.Dx() * f.rect.Dy()
	return 4*n*f.loop.steps <= maxFilm && n <= raster.MaxPatch
}

// opaque reports whether nothing under the window shows through film.
func (f *filmPart) opaque(film *scene.Film) bool {
	for i := 3; i < len(film.Pix); i += 4 {
		if film.Pix[i] != 255 {
			// Past the last frame, the last rows have empty cells.
			w := 4 * f.cols * f.rect.Dx()
			k := i/w/f.rect.Dy()*f.cols + i%w/(4*f.rect.Dx())
			return k >= f.loop.steps
		}
	}
	return true
}

// sweeps turns the frames drawn of f, the drawing as it lies under the light
// and lit by each layer in turn, into the pictures of film's light.
func (f *filmPart) sweeps(film *scene.Film) {
	n := 4 * f.rect.Dx() * f.rect.Dy()
	left := float32(f.rect.Min.X)
	film.From, film.To, film.Reach = f.light.from-left, f.light.to-left, f.light.reach
	for k, layer := range f.light.layers {
		sweep := scene.Sweep{Pix: make([]byte, n), Light: make([]byte, len(layer))}
		for i, v := range layer {
			sweep.Light[i] = byte(math.Round(float64(min(max(v, 0), 1)) * 255))
		}
		under, lit := f.pix[k*n:][:n], f.pix[(k+1)*n:][:n]
		for i := 0; i < n; i += 4 {
			if px := lit[i : i+3]; !bytes.Equal(px, under[i:i+3]) {
				copy(sweep.Pix[i:], px)
				sweep.Pix[i+3] = 255
			}
		}
		film.Sweeps = append(film.Sweeps, sweep)
	}
	film.Pix, film.Frames, film.Columns = nil, 0, 0
}

// eachRow calls fn with each row of frame k of film and the row of pix, of
// stride bytes, that shows there, until it returns false, which it reports.
func (f *filmPart) eachRow(film *scene.Film, k, stride int, fn func(cell, row []byte) bool, pix []byte) bool {
	w, _ := film.Size()
	o, n := film.Cell(k), 4*f.rect.Dx()
	for y := range f.rect.Dy() {
		if !fn(f.pix[4*((o.Y+y)*w+o.X):][:n], pix[y*stride:][:n]) {
			return false
		}
	}
	return true
}

// showsFilm reports whether what is drawn of f shows what its drawing paints
// now, by a few of its steps.
func (fs *films) showsFilm(f *filmPart, s *scene.Scene, at int32, bounds []image.Rectangle) bool {
	cut := fs.cutAround(s, at, f.ops, f.rect, bounds)
	film := &scene.Film{Rect: f.rect, Frames: f.loop.steps, Columns: f.cols}
	for i := range min(3, f.done) {
		k := f.done * i / min(3, f.done)
		pix, stride := fs.filmStep(f, s, cut, k)
		if pix == nil || !f.eachRow(film, k, stride, bytes.Equal, pix) {
			return false
		}
	}
	return true
}

// crowded reports whether another drawing that repeats reaches into the
// pixels of f, which would then change under its film.
func (fs *films) crowded(f *filmPart, s *scene.Scene, bounds []image.Rectangle) bool {
	return slices.ContainsFunc(fs.parts, func(o *filmPart) bool {
		if o == f {
			return false
		}
		at, ok := fs.find(o)
		return ok && int(at+o.ops) <= len(s.Ops) && (o.area(s, at, bounds).Overlaps(f.rect) || o.rect.Overlaps(f.rect))
	})
}

// area returns the pixels of the window that f painted, from op at, or may, as
// all of its box.
func (f *filmPart) area(s *scene.Scene, at int32, bounds []image.Rectangle) image.Rectangle {
	p := &f.painter
	b := f.box
	box := p.xf.Bounds(scene.Rect{X: b.X * p.scale, Y: b.Y * p.scale, W: b.W * p.scale, H: b.H * p.scale})
	area := pixelsAround(box)
	if p.clip != unbounded && !p.xf.Set {
		c := p.clip
		area = area.Intersect(pixelsAround(scene.Rect{X: c.X * p.scale, Y: c.Y * p.scale, W: c.W * p.scale, H: c.H * p.scale}))
	}
	return area.Union(inkOf(s.Ops[at:at+f.ops], bounds[at:at+f.ops])).Intersect(image.Rect(0, 0, s.Width, s.Height))
}

// pixelsAround returns the pixels r touches.
func pixelsAround(r scene.Rect) image.Rectangle {
	return image.Rect(int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y))), int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H))))
}

// inkOf returns where ops, which draw within bounds, draw.
func inkOf(ops []scene.Op, bounds []image.Rectangle) (area image.Rectangle) {
	for i := range ops {
		if k := ops[i].Kind; k != scene.OpPushClip && k != scene.OpPopClip {
			area = area.Union(bounds[i])
		}
	}
	return area
}

// cutAround has fs.cut hold what s draws within area, but for the n ops from
// at, and returns where among its operations those go.
func (fs *films) cutAround(s *scene.Scene, at, n int32, area image.Rectangle, bounds []image.Rectangle) int {
	ops, cut := fs.cut.Ops[:0], -1
	for i := 0; i < len(s.Ops); i++ {
		if i == int(at) && cut < 0 {
			cut = len(ops)
			if n > 0 {
				i += int(n) - 1
				continue
			}
		}
		switch s.Ops[i].Kind {
		case scene.OpPushClip:
		case scene.OpPopClip:
			if last := len(ops) - 1; last >= 0 && ops[last].Kind == scene.OpPushClip && cut != last+1 {
				ops = ops[:last] // nothing within the clip draws here
				continue
			}
		default:
			if !bounds[i].Overlaps(area) {
				continue
			}
		}
		ops = append(ops, s.Ops[i])
	}
	if cut < 0 {
		cut = len(ops)
	}
	fs.cut.Ops = ops
	return cut
}

// filmStep draws step k of f, painting it where cutAround left it out, at cut,
// and returns the pixels of f.rect, whose rows are stride bytes apart; none
// when it cannot be drawn so, or draws farther out.
func (fs *films) filmStep(f *filmPart, s *scene.Scene, cut, k int) (pix []byte, stride int) {
	fs.paintStep(f, s, cut, k, func(area image.Rectangle, bounds []image.Rectangle) {
		if area.In(f.rect) && raster.CanPatch(&fs.now, f.rect, bounds) {
			pix, stride = fs.patch.Draw(&fs.now, f.rect, bounds)
		}
	})
	return pix, stride
}

// paintStep paints step k of f among the ops of fs.cut, at cut, and has use
// look at fs.now, which holds both: area is where the step draws, and bounds
// where each op does. It reports false when the step cannot be told from its
// ops.
func (fs *films) paintStep(f *filmPart, s *scene.Scene, cut, k int, use func(area image.Rectangle, bounds []image.Rectangle)) bool {
	e := fs.e
	p := f.painter
	p.s = s
	from, asks, again, spilled, theme, outer := p.groupMark(), e.drawAsks, len(e.again), e.spilled(), e.theme, e.painter
	fs.drawing, fs.step, fs.k = true, f.loop.at(k), k
	e.theme, e.painter = f.theme, p
	f.fn(&p, f.box)
	e.theme, e.painter = theme, outer
	fs.drawing = false
	end := p.groupMark()
	defer p.takeBack(from, end)
	other := e.drawAsks != asks || len(e.again) != again
	e.drawAsks, e.again = asks, e.again[:min(again, len(e.again))]
	if other || e.spilled() != spilled || end.canvases != from.canvases || end.topCanvases != from.topCanvases || e.text.Full() {
		return false
	}
	own := s.Ops[from.ops:]
	ops := append(append(append(fs.now.Ops[:0], fs.cut.Ops[:cut]...), own...), fs.cut.Ops[cut:]...)
	fs.now = *s
	fs.now.Ops, fs.now.Canvases, fs.now.Films, fs.now.Frame, fs.now.KeptFrom, fs.now.Kept = ops, nil, nil, 0, 0, nil
	fs.one.Reach = 1
	fs.one.Diff(&fs.now)
	bounds := fs.one.Bounds()
	use(inkOf(own, bounds[cut:cut+len(own)]), bounds)
	return true
}

// filmClip is a clip around what signOf looks at: hashed once something drawn
// within it is, unless it cuts nothing there.
type filmClip struct {
	op     int
	hashed bool
	cuts   bool
}

var filmSeed = maphash.MakeSeed()

// signOf returns what tells what s draws within area, but for the n ops from
// at, from anything else drawn there, wherever both are; whether a clip around
// those cuts area; and false when it holds what no film can, or what may
// change without its ops.
func (fs *films) signOf(s *scene.Scene, at, n int32, area image.Rectangle, bounds []image.Rectangle) (sign uint64, clipped, ok bool) {
	var h maphash.Hash
	h.SetSeed(filmSeed)
	maphash.WriteComparable(&h, s.Text)
	maphash.WriteComparable(&h, s.Scale)
	fs.clips = fs.clips[:0]
	ox, oy := float32(area.Min.X), float32(area.Min.Y)
	enter := func() {
		for i := range fs.clips {
			if c := &fs.clips[i]; c.cuts && !c.hashed {
				c.hashed = true
				hashOp(&h, s, &s.Ops[c.op], ox, oy)
			}
		}
	}
	for i := 0; i < len(s.Ops); i++ {
		if i == int(at) {
			enter()
			h.WriteString("own")
			clipped = slices.ContainsFunc(fs.clips, func(c filmClip) bool { return c.cuts })
			if n > 0 {
				i += int(n) - 1
				continue
			}
		}
		op := &s.Ops[i]
		switch op.Kind {
		case scene.OpPushClip:
			fs.clips = append(fs.clips, filmClip{op: i, cuts: !covers(op, area)})
			continue
		case scene.OpPopClip:
			if last := len(fs.clips) - 1; last >= 0 {
				if fs.clips[last].hashed {
					h.WriteString("pop")
				}
				fs.clips = fs.clips[:last]
			}
			continue
		}
		if !bounds[i].Overlaps(area) {
			continue
		}
		if op.Kind == scene.OpHole || op.Kind == scene.OpEffect {
			return 0, false, false
		}
		enter()
		if op.Kind == scene.OpFill && covers(op, area) {
			// All one color there, however far it reaches around.
			maphash.WriteComparable(&h, scene.Op{Color: op.Color, Opacity: op.Opacity, Kind: scene.OpFill})
			continue
		}
		hashOp(&h, s, op, ox, oy)
	}
	return h.Sum64(), clipped, true
}

// covers reports whether op, a fill or a clip, is the same all over area: its
// corners and border lie beyond, and its paint is one color.
func covers(op *scene.Op, area image.Rectangle) bool {
	if op.Transform.Set || op.Paint != scene.PaintSolid || op.ImageIdx != 0 || op.Wide != 0 {
		return false
	}
	in := float32(0)
	for i := range 4 {
		// A continuous corner starts farther out than its radius.
		in = max(in, 1.6*op.Radii[i], op.Border[i])
	}
	r := op.Rect
	return r.X+in <= float32(area.Min.X) && r.Y+in <= float32(area.Min.Y) && r.X+r.W-in >= float32(area.Max.X) && r.Y+r.H-in >= float32(area.Max.Y)
}

// hashOp writes what op of s draws to h, from (ox, oy).
func hashOp(h *maphash.Hash, s *scene.Scene, op *scene.Op, ox, oy float32) {
	from := func(r scene.Rect) scene.Rect {
		return scene.Rect{X: steady(r.X - ox), Y: steady(r.Y - oy), W: r.W, H: r.H}
	}
	o := *op
	o.Start, o.End, o.ImageIdx, o.Stops, o.Wide = 0, 0, 0, [2]int32{}, 0
	if !o.Transform.Set {
		// One that is posed, or painted with a gradient, stays where it is.
		o.Rect = from(o.Rect)
		if o.Cast != (scene.Rect{}) {
			o.Cast = from(o.Cast)
		}
	}
	maphash.WriteComparable(h, o)
	if img := s.ImageOf(op); img != nil {
		maphash.WriteComparable(h, img)
		maphash.WriteComparable(h, img.Version())
	}
	for _, stop := range s.Stops[op.Stops[0]:op.Stops[1]] {
		maphash.WriteComparable(h, stop)
	}
	if op.Kind != scene.OpGlyphs {
		return
	}
	for _, g := range s.Glyphs[op.Start:op.End] {
		if m := s.GlyphTransform(&g); m.Set {
			maphash.WriteComparable(h, m)
		} else if !op.Transform.Set {
			g.X, g.Y = steady(g.X-ox), steady(g.Y-oy)
		}
		g.TransformIdx, g.Wide = 0, 0
		maphash.WriteComparable(h, g)
	}
}

// steady rounds v to a part of a pixel, for what moved to be where it was.
func steady(v float32) float32 { return float32(math.Round(float64(v)*64) / 64) }
