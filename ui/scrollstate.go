package ui

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/reactive"
)

// ScrollState is where a scroll container shows its content, kept by the
// app (TrackScroll): its reads are reactive, so that a binding or an
// effect reading Y follows the user scrolling, and the app scrolls it
// with ScrollTo. A state outlives the container: bound to another, as a
// page shown again, it scrolls it to where the last one was.
//
//	feed := ui.NewScrollState()
//	ui.ScrollView().TrackScroll(feed).Children(posts)
//	ui.Show(func() bool { return feed.Y() > 200 }, backToTop)
//
// The zero value is a container scrolled to its start as well, for a field
// of the app's own state. A state in use must not be copied.
type ScrollState struct {
	// place, scrolling, active and target are made when first used (signals).
	place     *reactive.Signal[scrollPlace]
	scrolling *reactive.Signal[bool]
	active    *reactive.Signal[bool]
	// target is where the last ScrollTo goes, while it waits for the
	// container's layout or glides there (Target).
	target *reactive.Signal[scrollTarget]
	// el is the container it is bound to, if any.
	el Element
	// want is a ScrollTo for the container's next layout, as a says.
	want   bool
	wantAt [2]float32
	wantA  []Animation
	// row is the row of a virtual list at the top of its view, and
	// how far into it, as the last frame showed it: bound to a list
	// again, the state shows that row there (wantRow), as the offset
	// alone, estimated over rows not measured, would not.
	row     rowPlace
	wantRow bool
}

// rowPlace is where a virtual list shows its rows: row i at the top of
// its view, off DIPs into it, or its end, which it follows (end). One that
// follows its end starts there: elsewhere it is away from where it starts, even
// at its top.
type rowPlace struct {
	i       int
	off     float64
	end, ok bool
	away    bool
}

// rowPlacer is a virtual list, which tells and takes where it shows its
// rows by row (rowPlace).
type rowPlacer interface {
	rowPlace() rowPlace
	setRowPlace(p rowPlace)
}

// scrollPlace is where a container scrolls, as ScrollState reads it.
type scrollPlace struct{ x, y, maxX, maxY float32 }

// scrollTarget is where a ScrollTo on its way goes, as Target reads it.
type scrollTarget struct {
	x, y float32
	on   bool
}

// NewScrollState returns the state of a container scrolled to its start.
func NewScrollState() *ScrollState { return new(ScrollState).signals() }

// signals returns the state with its signals made, as a zero one has none.
func (s *ScrollState) signals() *ScrollState {
	if s.place == nil {
		s.place = reactive.NewSignal(scrollPlace{})
		s.scrolling = reactive.NewSignal(false)
		s.active = reactive.NewSignal(false)
		// ScrollTo may be called as a view builds, as it was before it
		// kept its target.
		s.target = reactive.NewSignal(scrollTarget{}).OwnedWrite()
	}
	return s
}

// X and Y return how far the content is scrolled from its start, in
// DIPs, as the last frame showed it: right to left (Direction), X is how
// far it is scrolled right from its start at the right. A List's Y is as
// far down as the heights of its rows known put its view.
func (s *ScrollState) X() float32 { return s.signals().place.Get().x }

// Y returns how far the content is scrolled down from its top.
func (s *ScrollState) Y() float32 { return s.signals().place.Get().y }

// MaxX and MaxY return as far as X and Y go, as the content was laid
// out: Y is MaxY at the end.
func (s *ScrollState) MaxX() float32 { return s.signals().place.Get().maxX }

// MaxY returns as far as Y goes.
func (s *ScrollState) MaxY() float32 { return s.signals().place.Get().maxY }

// Scrolling reports whether a ScrollTo with an Animation is on its way.
func (s *ScrollState) Scrolling() bool { return s.signals().scrolling.Get() }

// Active reports whether the container scrolls in any way: as Scrolling
// says, and by a wheel's glide, a drag of its scroll bar, a finger and its
// fling, a touchpad and its momentum, and as its content springs back from
// past its end. What changes the content may wait for it to rest.
func (s *ScrollState) Active() bool { return s.signals().active.Get() }

// Target returns where the last ScrollTo goes, as it asked, while it is
// on its way: while it waits for the container to lay out, as on a page
// not shown, or for a state not bound yet, and while it glides there.
// ok is false once the container is there, as X and Y read: where it
// asked, or as near as the content let it go. An app that keeps where
// each view was, as a history does, saves the target of one on its way
// rather than the place it leaves.
//
//	x, y, ok := s.Target()
//	if !ok {
//		x, y = s.X(), s.Y()
//	}
func (s *ScrollState) Target() (x, y float32, ok bool) {
	t := s.signals().target.Get()
	return t.x, t.y, t.on
}

// ScrollTo scrolls the container to (x, y) from its start, as X and Y
// read, once it is laid out: at once, or, given an Animation, smoothly,
// as Element.ScrollTo does. math.MaxFloat32 is the end. A state not
// bound yet scrolls the container TrackScroll binds it to.
//
//	log.ScrollTo(0, math.MaxFloat32, ui.Smooth) // to the latest line
func (s *ScrollState) ScrollTo(x, y float32, a ...Animation) {
	if math.IsNaN(float64(x)) || math.IsNaN(float64(y)) {
		panic("ui: ScrollTo to NaN")
	}
	s.want, s.wantAt, s.wantA, s.wantRow = true, [2]float32{x, y}, a, false
	s.signals().target.Set(scrollTarget{x, y, true})
	if id := s.el.node(); id != 0 {
		s.el.c.e.mark(id, dirtyPaint)
	}
}

// TrackScroll keeps where the element, a scroll container (ScrollView, a
// List, a GridView), shows its content in s: s reads where the user
// scrolled it, and its ScrollTo scrolls it. Bound to a state already
// scrolled, the container starts where the state is, as a page shown
// again does where it was left.
func (el Element) TrackScroll(s *ScrollState) Element {
	id := el.node()
	if id == 0 || s == nil {
		return el
	}
	e := el.c.e
	s.signals().el = el
	if !s.want {
		if p := s.place.Peek(); p.x != 0 || p.y != 0 || s.row.away {
			s.want, s.wantAt, s.wantA = true, [2]float32{p.x, p.y}, nil
			s.wantRow = s.row.ok
		}
	}
	t, _ := e.tracks.(*scrollTracks)
	if t == nil {
		t = &scrollTracks{e: e}
		e.tracks = t
	}
	t.states = append(t.states, s)
	e.mark(id, dirtyPaint)
	return el
}

// scrollSyncer is what the frame calls of the ScrollStates bound in a
// window, nil until TrackScroll.
type scrollSyncer interface {
	// scrolled and gesture tell of a container that the wheel or a touchpad
	// scrolled, and of a touchpad's gesture that went by.
	scrolled(id nodeID)
	gesture(phase platform.ScrollPhase, momentum bool)
	sync(presented bool)
	cancelAnimation(id nodeID)
	supersede(id nodeID)
}

// scrollTracks are the ScrollStates bound to containers of a window.
type scrollTracks struct {
	e      *engine
	states []*ScrollState
	// last is the container scrolled last, and pad the one that a touchpad's
	// gesture scrolls, until padTill where its fingers lifted.
	last, pad nodeID
	padTill   time.Time
	// look looks again whether the states' containers scroll, while one does:
	// how each way of scrolling ends is its own affair.
	look func()
}

const (
	// padRests is how long after the last of its momentum, or after its
	// fingers lifted, a touchpad's gesture counts as over: momentum comes
	// with each frame, and no event tells of its end.
	padRests = 100 * time.Millisecond
	// activeLooks is how often a container that scrolls is looked at again.
	activeLooks = 50 * time.Millisecond
)

func (t *scrollTracks) scrolled(id nodeID) { t.last = id }

func (t *scrollTracks) gesture(phase platform.ScrollPhase, momentum bool) {
	if phase == platform.ScrollBegan {
		t.pad = 0
	}
	if pad := t.e.trackpad; t.last == 0 && pad != nil {
		t.last = pad.target // pulled past its end
	}
	if t.last != 0 {
		t.pad = t.last
	}
	t.last, t.padTill = 0, time.Time{}
	if momentum || phase == platform.ScrollEnded || phase == platform.ScrollCanceled {
		t.padTill = t.e.clock().Add(padRests)
	}
	t.refresh()
}

// refresh tells the states whether their containers scroll.
func (t *scrollTracks) refresh() {
	if t.pad != 0 && !t.padTill.IsZero() && !t.e.clock().Before(t.padTill) {
		t.pad = 0
	}
	any := false
	for _, s := range t.states {
		id := s.el.node()
		if id == 0 || s.el.c.e != t.e {
			continue
		}
		on := t.active(id)
		any = any || on
		s.active.Set(on)
	}
	if any && t.look == nil {
		t.look = t.e.scheduleDraw(activeLooks, func() {
			t.look = nil
			t.refresh()
		})
	}
}

func (t *scrollTracks) active(id nodeID) bool {
	e := t.e
	return id == t.pad || id == e.barDrag.id || e.glides(id) || e.touch != nil && e.touch.moves(id) ||
		slices.ContainsFunc(e.wheels, func(g wheelGlide) bool { return g.id == id })
}

// glides reports whether an animation scrolls id.
func (e *engine) glides(id nodeID) bool {
	m := e.ext[id].more.motion
	return e.n(id).flags&flagMoving != 0 && m != nil && m.tracks[propScroll] != nil
}

// cancelAnimation leaves instant requests and restored positions alone.
func (t *scrollTracks) cancelAnimation(id nodeID) {
	for _, s := range t.states {
		if s.want && len(s.wantA) != 0 && s.el.node() == id && s.el.c.e == t.e {
			s.want, s.wantA = false, nil
		}
	}
}

// supersede drops what a state still waits to scroll id to, as the place it
// kept from before: the app scrolled the container to one of its rows since.
func (t *scrollTracks) supersede(id nodeID) {
	for _, s := range t.states {
		if s.want && s.el.node() == id && s.el.c.e == t.e {
			s.want, s.wantA, s.wantRow = false, nil, false
		}
	}
}

// scrolledToRow tells the ScrollStates that the app scrolls id to a row.
func (e *engine) scrolledToRow(id nodeID) {
	if e.tracks != nil {
		e.tracks.supersede(id)
	}
}

// sync scrolls the containers of the states bound in this window as
// their ScrollTo asked, once laid out, and writes where they are into
// the states once the frame is presented.
func (t *scrollTracks) sync(presented bool) {
	e := t.e
	kept := t.states[:0]
	for _, s := range t.states {
		id := s.el.node()
		if id == 0 || s.el.c.e != e {
			if id == 0 && s.el.c != nil && s.el.c.e == e {
				// Its container went: the state, which may outlive the
				// window, holds it no more (#3373).
				s.el = Element{}
			}
			continue
		}
		dup := false
		for _, k := range kept {
			dup = dup || k == s
		}
		if !dup {
			kept = append(kept, s)
		}
		if presented {
			s.write(e, id)
		} else if s.want {
			s.apply(e, id)
		}
	}
	clear(t.states[len(kept):])
	t.states = kept
	if presented {
		t.refresh()
	}
}

// unbind lets go of the containers of the window's states, as it closes:
// a state kept beyond the window holds it no more, and keeps where it
// was, for the next container it is bound to (#3373).
func (t *scrollTracks) unbind() {
	for _, s := range t.states {
		if s.el.c != nil && s.el.c.e == t.e {
			s.el = Element{}
		}
	}
	t.states = nil
	if t.look != nil {
		t.look()
		t.look = nil
	}
}

// limits returns how far id scrolls, its offset and how far it goes,
// physical, and whether it scrolls sideways from the right.
func (e *engine) scrollLimits(id nodeID) (x, y, maxX, maxY float32, rtl bool) {
	xe := e.x(id)
	if v := virtualList(xe); v != nil {
		off, total, view := v.bar()
		x, maxX = sideLimits(v)
		return x, float32(off), maxX, float32(max(total-view, 0)), maxX > 0 && e.rtlAt(id)
	}
	n := e.n(id)
	return xe.scroll.scrollX, xe.scroll.scrollY, max(xe.scroll.contentW-n.w, 0), max(xe.scroll.contentH-n.h, 0), xe.scroll.scrollRTL
}

// apply scrolls the container as ScrollTo asked.
func (s *ScrollState) apply(e *engine, id nodeID) {
	if rp, ok := e.x(id).scroll.virt.(rowPlacer); ok && s.wantRow && virtualList(e.x(id)) != nil {
		// A list shown again: the row it showed at the top, where it was.
		s.want, s.wantA, s.wantRow = false, nil, false
		rp.setRowPlace(s.row)
		if x, _, maxX, _, rtl := e.scrollLimits(id); maxX > 0 {
			to := max(0, min(s.wantAt[0], maxX))
			if rtl {
				to = maxX - to
			}
			e.scrollStep(id, e.x(id), to-x, 0)
		}
		e.layout()
		return
	}
	_, _, maxX, maxY, rtl := e.scrollLimits(id)
	x, y := max(0, min(s.wantAt[0], maxX)), max(0, min(s.wantAt[1], maxY))
	if rtl {
		x = maxX - x
	}
	a := s.wantA
	s.want, s.wantA = false, nil
	if e.touch != nil {
		e.touch.lands(id)
	}
	e.scrollToAt(id, x, y, a)
	if virtualList(e.x(id)) != nil && len(a) == 0 {
		// Its rows are placed anew where it scrolled to.
		e.layout()
	}
}

// write sets the state to where the container is.
func (s *ScrollState) write(e *engine, id nodeID) {
	x, y, maxX, maxY, rtl := e.scrollLimits(id)
	if rtl {
		x = maxX - x
	}
	if rp, ok := e.ext[id].scroll.virt.(rowPlacer); ok {
		s.row = rp.rowPlace()
	} else {
		s.row = rowPlace{}
	}
	moving := e.glides(id)
	reactive.Batch(func() {
		s.place.Set(scrollPlace{x, y, maxX, maxY})
		s.scrolling.Set(moving)
		if !s.want && !moving {
			// There, in the frame that shows it.
			s.target.Set(scrollTarget{})
		}
	})
}
