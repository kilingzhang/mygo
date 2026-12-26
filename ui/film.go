package ui

import (
	"bytes"
	"image"
	"math"
	"slices"
	"sync"
	"sync/atomic"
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
// more frames for it. A frame that paints the view whole draws a few of the
// steps again: a film that no longer shows what the drawing would is taken
// away, and drawn anew once the drawing has kept still for a while.

const (
	// filmAfter is how long a drawing repeats in place before it is filmed.
	filmAfter = 500 * time.Millisecond
	// sweepAfter is that of a sweep, whose film is a few pictures.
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
	// Frames painting the view whole this close to each other, wholeRun in
	// a row, as in a scroll or a transition, move what they show: no film
	// is checked against each of them.
	wholeGap = 60 * time.Millisecond
	wholeRun = 3
	// loopWaits is how long a step of a loop is for the window to wait for
	// the next one, rather than draw at the rate of the steps, whose frames
	// would come now early, now late.
	loopWaits = 25 * time.Millisecond
)

// filmHost is a host whose window can play films.
type filmHost interface{ playsFilms() bool }

// loopAsk is the loop a drawing asked to go on (Painter.AnimationLoop).
type loopAsk struct {
	period time.Duration
	steps  int
	// sweep tells that the steps are not moments of it, but the drawing
	// under the light, and lit by each of its layers (Painter.AnimationSweep).
	sweep bool
}

// sweepAsk is the light of a sweep, in pixels of the window.
type sweepAsk struct {
	from, to, reach float32
	layers          [][]float32
}

func (a *sweepAsk) same(b *sweepAsk) bool {
	return a.from == b.from && a.to == b.to && a.reach == b.reach && slices.EqualFunc(a.layers, b.layers, slices.Equal[[]float32])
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

// filmPart is a part of the window (paintPart) that asked for a loop, and
// what is drawn of its film.
type filmPart struct {
	id    uint64
	kind  partKind
	loop  loopAsk
	light sweepAsk
	// since is when it started to repeat in place, and drawn where its part
	// is in engine.drawn, -1 while the window paints none.
	since time.Time
	drawn int
	// rect is what the film covers, pix the frames drawn, done how many,
	// and film what the scene plays once all are.
	rect  image.Rectangle
	cols  int
	pix   []byte
	done  int
	film  *scene.Film
	patch raster.Patch
}

// films is the state of a window's films.
type films struct {
	parts []*filmPart
	// step, while drawing, is where in the period a drawing is painted, for
	// the film rather than for the window, and k which step that is.
	drawing bool
	step    time.Duration
	k       int
	// id and kind are the part painting (Painter.part).
	id   uint64
	kind partKind
	// whole is when the view was last painted whole, and run how many times
	// it was in a row, each wholeGap after the other at most.
	whole time.Time
	run   int
	// all finds where the operations of the window's scene draw, one where
	// those of a film's frame do, which cut holds what lies around of.
	all, one scene.Differ
	cut, now scene.Scene
}

var (
	settleFilms atomic.Pointer[func(rt *engine, whole bool)]
	linkFilms   sync.Once
)

// AnimationLoop asks for the element to be painted again, for a drawing that
// repeats every period, fps steps a second: a spinner, or a light running over
// a label. It returns where in the period the drawing is, which counts from
// where the wall clock is at a whole number of periods, so that drawings of one
// period move together.
//
// What the drawing paints is to follow from that alone, not from Now: where
// the system can play a drawing by itself (macOS), the window draws a period
// of it ahead, and then neither builds nor paints for it, however long it
// goes on. Such a drawing paints within the element or close around it, and
// asks for no other frames.
func (p *Painter) AnimationLoop(period time.Duration, fps float32) time.Duration {
	linkFilms.Do(func() { settle := (*engine).settleFilms; settleFilms.Store(&settle) })
	rt := p.rt
	if period <= 0 || fps <= 0 {
		return 0
	}
	loop := loopAsk{period: period, steps: max(1, int(math.Round(period.Seconds()*float64(fps))))}
	rt.mixed = rt.mixed || rt.loop.steps > 0 && rt.loop != loop
	rt.loop = loop
	p.asks()
	if rt.films.drawing {
		return rt.films.step
	}
	at := loop.now(rt.c.now)
	if loop.at(1) < loopWaits {
		rt.repainting = true
		rt.repaintRate = max(rt.repaintRate, fps)
		return at
	}
	k := loop.step(at)
	if next := rt.c.now.Add(loop.at(k+1) - at); rt.repaintAt.IsZero() || next.Before(rt.repaintAt) {
		rt.repaintAt = next
	}
	return loop.at(k)
}

// AnimationSweep asks for the element to be painted again, for a light that
// runs over a drawing, as one over the label of what works: its middle goes
// from from to to in a period, then starts over, fps steps a second. The light
// is made of layers, each changing the drawing further, as one adding a glow
// around a text and one turning its color; a layer is how strongly it shows, 0
// to 1, at points evenly apart from reach left of the middle to reach right.
//
// It returns where the middle of the light is, and what to paint: with layer
// less than 0, the drawing as it is with the light there; else the whole
// drawing as if the first layer layers were fully in everywhere, none for 0,
// without a light. The latter is for the system to play the light by itself
// (macOS), as with AnimationLoop, whose rules hold here too; unlike a loop's,
// what it keeps for that is small, however large the drawing.
func (p *Painter) AnimationSweep(period time.Duration, fps, from, to, reach float32, layers ...[]float32) (x float32, layer int) {
	linkFilms.Do(func() { settle := (*engine).settleFilms; settleFilms.Store(&settle) })
	rt := p.rt
	if period <= 0 || fps <= 0 {
		return from, 0
	}
	loop := loopAsk{period, 1 + len(layers), true}
	light := sweepAsk{layers: layers}
	a, b := transformRect(p.transform, Rect{X: from, W: reach}), transformRect(p.transform, Rect{X: to})
	light.from, light.to, light.reach = a.X*p.scale, b.X*p.scale, a.W*p.scale
	rt.mixed = rt.mixed || rt.loop.steps > 0
	rt.loop, rt.sweep = loop, light
	p.asks()
	if rt.films.drawing {
		return from, rt.films.k
	}
	rt.repainting = true
	rt.repaintRate = max(rt.repaintRate, fps)
	x = from + (to-from)*float32(loop.now(rt.c.now).Seconds()/period.Seconds())
	if p.drawing {
		for _, f := range rt.films.parts {
			if f.id == rt.films.id && f.kind == rt.films.kind && f.film != nil && f.loop == loop {
				rt.rested = true
				return x, 0
			}
		}
	}
	return x, -1
}

// plays reports whether the system plays the part, whose drawing then asks
// for no frames.
func (pt *paintPart) plays() bool {
	return pt.film != nil && pt.film.film != nil && (!pt.loop.sweep || pt.rested)
}

// beginWhole notes that the view is about to be painted whole.
func (fs *films) beginWhole(now time.Time) {
	if fs.run++; now.Sub(fs.whole) > wholeGap {
		fs.run = 0
	}
	fs.whole = now
	if fs.run >= wholeRun {
		for _, f := range fs.parts {
			f.again(now)
		}
	}
}

// settleFilms goes on with the films of the frame painted, whole or in
// parts, before it is presented.
func (rt *engine) settleFilms(whole bool) {
	fs, s := &rt.films, &rt.scene
	clear(s.Films)
	s.Films = s.Films[:0]
	host, ok := rt.host.(filmHost)
	if !ok || !host.playsFilms() || rt.insp.open || rt.drag != nil || rt.noParts || rt.transient {
		fs.parts = nil
		for i := range rt.drawn {
			rt.drawn[i].film = nil
		}
		return
	}
	now := time.Now()
	for _, f := range fs.parts {
		f.drawn = -1
	}
	for i := range rt.drawn {
		pt := &rt.drawn[i]
		pt.film = nil
		if pt.loop.steps == 0 || pt.mixed {
			continue
		}
		k := slices.IndexFunc(fs.parts, func(f *filmPart) bool { return f.id == pt.e.id && f.kind == pt.kind })
		if k < 0 {
			k = len(fs.parts)
			fs.parts = append(fs.parts, &filmPart{id: pt.e.id, kind: pt.kind, since: now, drawn: -1})
		}
		f := fs.parts[k]
		if f.drawn >= 0 {
			continue // two elements with one ID
		}
		if f.loop != pt.loop || !f.light.same(&pt.sweep) {
			moved := f.film != nil && f.loop == pt.loop
			f.loop, f.light = pt.loop, pt.sweep
			f.again(now)
			if moved {
				f.since = now.Add(-filmAfter) // the light was taken away for it
			}
		}
		f.drawn, pt.film = i, f
	}
	fs.parts = slices.DeleteFunc(fs.parts, func(f *filmPart) bool { return f.drawn < 0 })
	bounds := []image.Rectangle(nil)
	for _, f := range fs.parts {
		if whole && fs.run >= wholeRun {
			continue
		}
		after := filmAfter
		if f.loop.sweep {
			after = sweepAfter
		}
		check := whole && f.done > 0
		if !check && (f.film != nil || now.Sub(f.since) < after) {
			continue
		}
		if bounds == nil {
			fs.all.Reach = 1
			fs.all.Diff(s)
			bounds = fs.all.Bounds()
		}
		switch {
		case check && !rt.showsFilm(f, bounds):
			f.again(now)
			if f.loop.sweep {
				// At once: what was painted waits for its light.
				rt.drawFilm(f, bounds, now)
			}
		case f.film == nil:
			rt.drawFilm(f, bounds, now)
		}
	}
	for _, f := range fs.parts {
		if rt.drawn[f.drawn].plays() {
			s.Films = append(s.Films, f.film)
		}
	}
}

// again has f drawn anew once it has kept still for filmAfter from now.
func (f *filmPart) again(now time.Time) {
	f.since, f.rect, f.done, f.film, f.pix = now, image.Rectangle{}, 0, nil, nil
}

// drawFilm draws the next steps of f, for filmSlice at most.
func (rt *engine) drawFilm(f *filmPart, bounds []image.Rectangle, now time.Time) {
	pt := &rt.drawn[f.drawn]
	if f.done == 0 {
		f.rect = f.rect.Union(rt.partArea(pt, bounds))
		w, h := f.rect.Dx(), f.rect.Dy()
		if f.rect.Empty() || 4*w*h*f.loop.steps > maxFilm || w*h > raster.MaxPatch || rt.crowded(f, bounds) {
			f.again(now.Add(filmRest))
			return
		}
		if f.cols = (f.loop.steps*h + filmHigh - 1) / filmHigh; f.loop.sweep {
			f.cols = 1
		}
		cw, ch := (&scene.Film{Rect: f.rect, Frames: f.loop.steps, Columns: f.cols}).Size()
		f.pix = make([]byte, 4*cw*ch)
	}
	at := rt.cutAround(pt, f.rect, bounds)
	film := &scene.Film{Rect: f.rect, Pix: f.pix, Frames: f.loop.steps, Columns: f.cols, Period: f.loop.period}
	for start := time.Now(); f.done < f.loop.steps; f.done++ {
		if f.done > 0 && !f.loop.sweep && time.Since(start) >= filmSlice {
			return
		}
		pix, stride, area := rt.filmStep(f, pt, at, f.done)
		if pix == nil {
			f.again(now.Add(filmRest))
			return
		}
		if !area.In(f.rect) {
			// It draws farther out at this step: from the start, with room.
			f.done, f.pix, f.rect = 0, nil, f.rect.Union(area)
			if f.loop.sweep {
				rt.drawFilm(f, bounds, now)
			}
			return
		}
		f.eachRow(film, f.done, stride, func(cell, row []byte) bool { copy(cell, row[:len(cell)]); return true }, pix)
	}
	if f.loop.sweep {
		f.sweeps(film)
	}
	f.film = film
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
		under, lit := f.cell(film, k), f.cell(film, k+1)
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

// cell returns the pixels of frame k of film, which stands in one column.
func (f *filmPart) cell(film *scene.Film, k int) []byte {
	n := 4 * f.rect.Dx() * f.rect.Dy()
	return f.pix[k*n:][:n]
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

// showsFilm reports whether what is drawn of f shows what its part would
// paint now, by a few of its steps.
func (rt *engine) showsFilm(f *filmPart, bounds []image.Rectangle) bool {
	pt := &rt.drawn[f.drawn]
	if rt.crowded(f, bounds) {
		return false
	}
	at := rt.cutAround(pt, f.rect, bounds)
	film := &scene.Film{Rect: f.rect, Frames: f.loop.steps, Columns: f.cols}
	for i := range min(3, f.done) {
		k := f.done * i / min(3, f.done)
		pix, stride, area := rt.filmStep(f, pt, at, k)
		if pix == nil || !area.In(f.rect) || !f.eachRow(film, k, stride, bytes.Equal, pix) {
			return false
		}
	}
	return true
}

// crowded reports whether another part that paints by itself reaches into
// the pixels of f, which would then change under its film.
func (rt *engine) crowded(f *filmPart, bounds []image.Rectangle) bool {
	for i := range rt.drawn {
		if pt := &rt.drawn[i]; i != f.drawn && rt.partArea(pt, bounds).Overlaps(f.rect) {
			return true
		}
	}
	return false
}

// partArea returns the pixels of the window that part pt painted, or may, as
// all of its box.
func (rt *engine) partArea(pt *paintPart, bounds []image.Rectangle) image.Rectangle {
	b := transformRect(pt.painter.transform, pt.box)
	k := pt.painter.scale
	area := image.Rect(int(math.Floor(float64(b.X*k))), int(math.Floor(float64(b.Y*k))),
		int(math.Ceil(float64((b.X+b.W)*k))), int(math.Ceil(float64((b.Y+b.H)*k))))
	c := pt.painter.clip
	area = area.Intersect(image.Rect(int(c.X*k), int(c.Y*k), int(math.Ceil(float64((c.X+c.W)*k))), int(math.Ceil(float64((c.Y+c.H)*k)))))
	return area.Union(inked(rt.scene.Ops[pt.start:pt.end], bounds[pt.start:pt.end])).Intersect(image.Rect(0, 0, rt.scene.Width, rt.scene.Height))
}

// inked returns where ops, which draw within bounds, draw.
func inked(ops []scene.Op, bounds []image.Rectangle) (area image.Rectangle) {
	for i := range ops {
		if k := ops[i].Kind; k != scene.OpPushClip && k != scene.OpPopClip {
			area = area.Union(bounds[i])
		}
	}
	return area
}

// cutAround has films.cut hold what the scene draws within area, but for
// part pt, and returns where among its operations those of pt go.
func (rt *engine) cutAround(pt *paintPart, area image.Rectangle, bounds []image.Rectangle) int {
	cut, s := &rt.films.cut, &rt.scene
	clear(cut.Ops)
	ops, at := cut.Ops[:0], -1
	for i := 0; i < len(s.Ops); i++ {
		if i == pt.start {
			at = len(ops)
			if i = pt.end - 1; pt.start == pt.end {
				i = pt.start
			} else {
				continue
			}
		}
		switch op := &s.Ops[i]; op.Kind {
		case scene.OpPushClip:
		case scene.OpPopClip:
			if n := len(ops) - 1; n >= 0 && ops[n].Kind == scene.OpPushClip && at != n+1 {
				ops = ops[:n] // nothing within the clip draws here
				continue
			}
		default:
			if !bounds[i].Overlaps(area) {
				continue
			}
		}
		ops = append(ops, s.Ops[i])
	}
	if at < 0 {
		at = len(ops)
	}
	*cut = *s
	cut.Ops, cut.Canvases, cut.Films = ops, nil, nil
	return at
}

// filmStep draws step k of f, painting its part pt into what cutAround left,
// at, and returns the pixels of f.rect, whose rows are stride bytes apart,
// and where the part drew; nil when it cannot be drawn so.
func (rt *engine) filmStep(f *filmPart, pt *paintPart, at, k int) (pix []byte, stride int, area image.Rectangle) {
	fs, s := &rt.films, &rt.scene
	from := groupMark{len(s.Ops), len(s.Glyphs), len(s.Stops), len(s.Effects), len(s.Words), len(s.Wide), len(s.Canvases), len(rt.drawn)}
	uses, opened, asked := rt.text.TransientUses(), rt.paths.spill.opened, rt.frameAsks
	rt.painting, fs.drawing, fs.step, fs.k = true, true, f.loop.at(k), k
	rt.painter = pt.painter
	p := &rt.painter
	p.under = append(rt.under[:0], pt.under...)
	p.holes = append(rt.holes[:0], pt.holes...)
	p.drawing = true
	p.part(pt.e, pt.box, pt.kind)
	p.drawing = false
	rt.painting, fs.drawing, rt.frameAsks = false, false, asked
	rt.under, rt.holes = p.under[:0], p.holes[:0]
	defer p.takeBack(&from, len(s.Canvases))
	if rt.text.TransientUses() != uses || rt.paths.spill.opened != opened || len(s.Canvases) != from.canvases || rt.text.Full() {
		return nil, 0, area
	}
	own := s.Ops[from.ops:]
	clear(fs.now.Ops)
	ops := append(append(append(fs.now.Ops[:0], fs.cut.Ops[:at]...), own...), fs.cut.Ops[at:]...)
	fs.now = *s
	fs.now.Ops, fs.now.Canvases, fs.now.Films = ops, nil, nil
	fs.one.Reach = 1
	fs.one.Diff(&fs.now)
	bounds := fs.one.Bounds()
	area = inked(own, bounds[at:at+len(own)])
	if !area.In(f.rect) {
		return []byte{}, 0, area // for want of room
	}
	if !raster.CanPatch(&fs.now, f.rect, bounds) {
		return nil, 0, area
	}
	pix, stride = f.patch.Draw(&fs.now, f.rect, []image.Rectangle{f.rect}, bounds)
	return pix, stride, area
}
