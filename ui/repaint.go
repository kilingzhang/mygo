package ui

import (
	"time"

	"github.com/egoist/mygo/internal/scene"
)

// Frames that only paint again. A drawing that moves with the time
// (Painter.AnimationFrame, AnimationFrameRate, After) while nothing else
// changes has the next frame paint the elements of this one again, without
// building the view; yet painting them all again, every background, text
// run and Draw callback of the window, costs as much as what the window
// shows. So the frame painting the window keeps, for each Draw or DrawOver
// callback that asked to be painted again, or text whose TextUpTo did, the
// operations of the scene it painted and the painter as it was: a frame that
// only paints again runs those alone, as they were, and puts what they paint
// in the place of what they painted, in the last frame's scene. Anything else
// asking for such a frame (a pose moving, a drawing in a canvas or a
// layer, content changing) has the frame paint the window whole, as do the
// inspector and a drag.

// paintPart is what element e paints by itself, as kind tells, with box, that
// painted the operations of the window's scene from start to end, with the
// painter as it was then, its opaque backgrounds and holes apart.
type paintPart struct {
	e          *node
	kind       partKind
	box        Rect
	start, end int
	painter    Painter
	under      []opaqueBox
	holes      []Rect
	// frameAsks is what it asked of the frames after, and film its film,
	// when it asked for a loop alone.
	frameAsks
	film *filmPart
	// from and to are where it painted the frame being painted, at the
	// end of the scene's operations.
	from, to int
}

// partKind is what of an element can be painted again alone.
type partKind uint8

const (
	partUnder partKind = iota // its Draw callback
	partOver                  // its DrawOver callback
	partText                  // its text, up to where TextUpTo tells
)

func (p *Painter) part(e *node, box Rect, kind partKind) {
	p.rt.films.id, p.rt.films.kind = e.id, kind
	switch kind {
	case partUnder:
		e.paintFn(p, box)
	case partOver:
		e.paintAfterFn(p, box)
	case partText:
		p.textUpTo(e)
	}
}

// frameAsks is what drawings ask of the frames after the one painted.
type frameAsks struct {
	// repainting tells that a drawing moves, painted again repaintRate times
	// a second at most, at the display's rate with repaintFull; repaintAt is
	// when one changes next (Painter.After), if any does.
	repainting  bool
	repaintRate float32
	repaintFull bool
	repaintAt   time.Time
	// loop is the loop a drawing asked for (Painter.AnimationLoop), and
	// mixed tells that it asked for other frames too.
	loop  loopAsk
	mixed bool
	// sweep is the light of a loop that is one (Painter.AnimationSweep), and
	// rested tells that the drawing painted what lies under it, unlit, for
	// the system to play it over.
	sweep  sweepAsk
	rested bool
}

// merge adds what b asks.
func (a *frameAsks) merge(b *frameAsks) {
	a.repainting = a.repainting || b.repainting
	a.repaintRate = max(a.repaintRate, b.repaintRate)
	a.repaintFull = a.repaintFull || b.repaintFull
	if !b.repaintAt.IsZero() && (a.repaintAt.IsZero() || b.repaintAt.Before(a.repaintAt)) {
		a.repaintAt = b.repaintAt
	}
}

// settleAsks ends the painting of a frame, whole or in parts: the window asks
// for the frames its parts do, but for those the system plays (films).
func (rt *engine) settleAsks(whole bool) {
	if settle := settleFilms.Load(); settle != nil {
		(*settle)(rt, whole)
	}
	for i := range rt.drawn {
		if pt := &rt.drawn[i]; !pt.plays() {
			rt.merge(&pt.frameAsks)
		}
	}
}

// draw paints the part of e that kind tells of with box, noting what it
// painted when it asks to be painted again (paintPart).
func (p *Painter) draw(e *node, box Rect, kind partKind) {
	if p.drawing || p.s != &p.rt.scene {
		// Into a layer or a canvas, painted whole.
		p.part(e, box, kind)
		return
	}
	rt := p.rt
	start, state, uses := len(p.s.Ops), *p, rt.text.TransientUses()
	// Layers of paths drawn on the CPU end where a part does, which is
	// painted again alone (pathSpill).
	sp := &rt.paths.spill
	sp.run++
	opened := sp.opened
	p.drawing, p.asked = true, false
	asks := rt.frameAsks
	rt.frameAsks = frameAsks{}
	p.part(e, box, kind)
	asks, rt.frameAsks = rt.frameAsks, asks
	p.drawing = false
	sp.run++
	if !p.asked {
		rt.merge(&asks) // of something it called, as Services.Repaint
	} else {
		rt.partTransient += rt.text.TransientUses() - uses
		sp.inParts += sp.opened - opened
		rt.drawn = append(rt.drawn, paintPart{e: e, kind: kind, box: box, start: start, end: len(p.s.Ops), painter: state, frameAsks: asks,
			under: append([]opaqueBox(nil), state.under...), holes: append([]Rect(nil), state.holes...)})
	}
}

// asks notes that the drawing painting asks to be painted again: by
// itself, as its part, from a Draw or DrawOver callback of the window's
// painting, else with the whole window.
func (p *Painter) asks() {
	if p.drawing {
		p.asked = true
	} else {
		p.rt.untracked = true
	}
}

// partsGrowth is how much more glyphs, stops, effects, colors and words a
// scene painted in parts holds than it did painted whole, past which the
// next frame paints it whole: what the parts painted before stays in them.
const partsGrowth = 4096

// sceneData returns how many glyphs, stops, effects, colors and words s
// holds.
func sceneData(s *scene.Scene) int {
	return len(s.Glyphs) + len(s.Stops) + len(s.Effects) + len(s.Wide) + len(s.Words)
}

// repaintParts paints the parts of the last frame painted again (see
// paintPart), and reports whether it could: false when the window must be
// painted whole, as when the glyph atlases, which every window shares,
// moved or forgot the glyphs the rest of the scene draws, as another
// window making room in them does, or when the rest of the scene draws
// masks drawn for its frame alone, in room of the atlas that the frames
// since drew over: painted whole again, they last.
func (rt *engine) repaintParts() bool {
	s := &rt.scene
	if rt.untracked || len(rt.drawn) == 0 || rt.insp.open || rt.drag != nil || rt.noParts ||
		sceneData(s) > 2*rt.partsBase+partsGrowth || atlasGenerations(s) != rt.atlases || rt.transient {
		return false
	}
	rt.painting = true
	defer func() { rt.painting = false }()
	rt.partPaints++
	rt.paths.spill.beginPaint()
	n := len(s.Ops)
	// The canvases the last frame drew are drawn: those the parts draw
	// anew are this frame's.
	clear(s.Canvases)
	s.Canvases = s.Canvases[:0]
	for i := range rt.drawn {
		pt := &rt.drawn[i]
		if pt.plays() {
			// The system plays it, over what it painted last.
			pt.from, pt.to = pt.start, pt.end
			continue
		}
		rt.painter = pt.painter
		p := &rt.painter
		p.under = append(rt.under[:0], pt.under...)
		p.holes = append(rt.holes[:0], pt.holes...)
		// A part that no longer asks to be painted again stays, as what
		// it painted last stays in the scene.
		pt.from = len(s.Ops)
		p.drawing, p.asked = true, false
		rt.paths.spill.run++
		asks := rt.frameAsks
		rt.frameAsks = frameAsks{}
		p.part(pt.e, pt.box, pt.kind)
		pt.frameAsks, rt.frameAsks = rt.frameAsks, asks
		rt.paths.spill.run++
		p.drawing = false
		pt.to = len(s.Ops)
		rt.under, rt.holes = p.under[:0], p.holes[:0]
	}
	ops, last := rt.partOps[:0], 0
	for i := range rt.drawn {
		pt := &rt.drawn[i]
		ops = append(ops, s.Ops[last:pt.start]...)
		start := len(ops)
		ops = append(ops, s.Ops[pt.from:pt.to]...)
		last, pt.start, pt.end = pt.end, start, len(ops)
	}
	ops = append(ops, s.Ops[last:n]...)
	clear(s.Ops)
	rt.partOps, s.Ops = s.Ops[:0], ops
	rt.finishSpills()
	return true
}
