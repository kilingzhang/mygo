package ui

import (
	"math"
	"slices"
)

// InPlaceOn is DynamicOn for a part that stays the part it was to those who
// look at it: what fn makes takes over from the elements in the same places
// before it, those with the same Key first, and then those of the same kind,
// in order. An element that takes over goes on from where the one before it
// was: it scrolls where that did, its Transition starts from what that showed,
// a press on that clicks it, and it plays no Enter. What has none to take over
// from enters, and what nothing takes over from exits. A menu, a popover or a
// dialog opened in the part stays open as it is.
//
//	ui.InPlaceOn(version.Get, func(int) {
//		detailsView(model)
//	})
//
// While something in the part follows the pointer, as a slider being dragged,
// the part waits with being made anew.
//
// It suits a part made of plain values, too many or too entangled to bind one
// by one. Binding what changes costs less, and keeps what an element holds by
// itself, as a text selected.
func InPlaceOn[K comparable](key func() K, fn func(K)) {
	dynamicOnKey(key, fn, sameDynamicKey[K], true)
}

// takeover is a part being made anew in place: what showed, what its layers
// were, and what takes over from what.
type takeover struct {
	c      *Context
	e      *engine
	id     nodeID // the part's group
	layers []*layer
	next   int // the layers taken over from so far
	pairs  []takenOver
	// swapped are the layers that take over from one before them.
	swapped [][2]*layer
	// keeps says that a layer is being made that takes over from one before
	// it: the focus stays where it is in that, whatever takes it as the layer
	// opens (Element.Focus).
	keeps bool
	// autos are the elements that asked for the focus as they first show
	// (AutoFocus). One that takes over showed before, and gets none.
	autos []autoFocus
	outer *takeover
}

type autoFocus struct {
	id  nodeID
	off *bool
}

// takenOver is an element that takes over from another.
type takenOver struct {
	was, now nodeID
	// look is what was showed, for now's transition to start from; nil
	// without one.
	look *cstyle
	// box is where was lay in its parent, laid whether it did.
	box  Rect
	laid bool
	// at is where was scrolled, nil where it did not.
	at *scrolledTo
}

// scrolledTo is where a scroll container was, as a ScrollState says it.
type scrolledTo struct {
	x, y float32
	row  rowPlace
}

// held reports whether something in the part follows the pointer, which it
// would lose as it is made anew.
func (d *dynamic) held() bool {
	if d.heldIn(d.id) {
		return true
	}
	for _, l := range d.c.e.layersOf(d.id) {
		if d.heldIn(l.root) {
			return true
		}
	}
	return false
}

// heldIn is held for what is in id: the part's own group, or a layer opened
// from it.
func (d *dynamic) heldIn(id nodeID) bool {
	e := d.c.e
	if b := e.barDrag.id; b != 0 && e.within(b, id) {
		return true
	}
	if e.touch != nil && e.byFinger && e.holdsIn(id) {
		return true
	}
	p := e.pressed
	if p == 0 || !e.within(p, id) {
		return false
	}
	for ; p != id && p != 0; p = e.n(p).parent {
		x := e.ext[p]
		if x == nil {
			continue
		}
		if x.more.onPointer != nil || x.more.touch != nil && x.more.touch.drags != 0 || x.more.motion != nil && x.more.motion.drag != nil {
			return true
		}
	}
	return false
}

// holdsIn reports whether a finger pans a container in id.
func (e *engine) holdsIn(id nodeID) bool {
	for c := e.n(id).first; c != 0; c = e.n(c).next {
		if x := e.ext[c]; x != nil && x.scroll != &emptyScroll && e.touch.holds(c) || e.holdsIn(c) {
			return true
		}
	}
	return false
}

// wait makes the part anew once nothing in it is held.
func (d *dynamic) wait(fn func()) {
	if d.waits {
		return
	}
	d.waits = true
	e := d.c.e
	var again func()
	again = func() {
		switch {
		case d.group.node() == 0:
			d.waits = false
		case d.held():
			e.beforeLayout = append(e.beforeLayout, again)
		default:
			d.waits = false
			untracked(func() { d.run(fn) })
		}
	}
	e.beforeLayout = append(e.beforeLayout, again)
	e.wake()
}

// takeOver begins making the part anew.
func (d *dynamic) takeOver() *takeover {
	e := d.c.e
	t := &takeover{c: d.c, e: e, id: d.id, outer: e.takes}
	t.layers = e.layersOf(d.id)
	return t
}

// layersOf are the open layers that are opened from something in id.
func (e *engine) layersOf(id nodeID) (ls []*layer) {
	for _, l := range e.layers {
		if !l.ghost && l.open && (l.from != 0 && e.within(l.from, id) || l.anchor != 0 && e.within(l.anchor, id)) {
			ls = append(ls, l)
		}
	}
	return ls
}

// opening is asked as l opens in the part being made: whether it takes over
// from one before it, and so comes in with no Enter.
func (t *takeover) opening(l *layer) bool {
	if t.next >= len(t.layers) || t.layers[t.next].flags&^mutable != l.flags&^mutable {
		return false
	}
	was := t.layers[t.next]
	t.next++
	t.swapped = append(t.swapped, [2]*layer{was, l})
	l.goesOn(t.e, was)
	return true
}

// goesOn has l show where was did, if that is a context menu.
func (l *layer) goesOn(e *engine, was *layer) {
	if was.byFrom && l.target != 0 {
		l.asked(e, l.target, was.at)
	}
}

// rows keeps the layers that rows of a list opened, in a part that is made
// anew: a list makes its rows as the frame lays it out, and what they open then
// goes on for the one before it (opensAgain).
func (t *takeover) rows() {
	e := t.e
	for _, l := range t.layers[t.next:] {
		at := l.anchor
		if l.byFrom || at == 0 {
			at = l.from
		}
		for ; at != 0 && at != t.id; at = e.n(at).parent {
			if x := e.ext[at]; x != nil && x.scroll != nil && x.scroll.virt != nil {
				l.quiet = true
				e.reopen = append(e.reopen, *l) // as it is before it closes
				break
			}
		}
	}
	if len(e.reopen) > 0 {
		e.beforeLayout = append(e.beforeLayout, func() { e.reopen = nil })
	}
}

// opensAgain is asked as l opens outside a part being made: whether it goes on
// for one of a row before it, and so comes in with no Enter.
func (e *engine) opensAgain(l *layer) bool {
	for i := range e.reopen {
		was := e.reopen[i]
		if was.flags&^mutable == l.flags&^mutable && was.byFrom == (l.target != 0) {
			e.reopen = slices.Delete(e.reopen, i, i+1)
			l.ret, l.retGen = was.ret, was.retGen
			l.goesOn(e, &was)
			return true
		}
	}
	return false
}

// keepingFocus runs fn, which makes a layer that takes over.
func (t *takeover) keepingFocus(fn func()) {
	was := t.keeps
	t.keeps = true
	defer func() { t.keeps = was }()
	fn()
}

// built pairs what the part made, in g, with what showed, and notes what that
// showed, which is about to go. What nothing takes over from moves into what
// took over from the element holding it, to exit there.
func (t *takeover) built(g nodeID) {
	e := t.e
	t.pair(t.id, g, g)
	for _, s := range t.swapped {
		was, now := s[0], s[1]
		t.pairs = append(t.pairs, t.of(was.root, now.root))
		t.pair(was.root, now.root, 0)
		// It closes at once, and keeps the focus where it is: in what takes
		// over from it.
		was.quiet = true
		now.ret, now.retGen = was.ret, was.retGen
	}
	t.rows()
	for _, a := range t.autos {
		*a.off = slices.ContainsFunc(t.pairs, func(p takenOver) bool { return p.now == a.id })
	}
	if e.focused != 0 && len(t.swapped) > 0 {
		for _, p := range t.pairs {
			if p.was == e.focused && e.n(p.now).flags&(flagFocusable|flagTextInput) != 0 {
				from := e.widgetOf(p.was)
				e.setFocus(p.now, e.focusVisible)
				if c, ok := e.widgetOf(p.now).(editCarrier); ok && from != nil {
					c.carry(from, true)
				}
				break
			}
		}
	}
	for _, s := range t.swapped {
		if now := s[1]; e.focused != 0 && e.within(e.focused, s[0].root) {
			// Nothing took over from what had it.
			to := now.panel
			if to == 0 || e.n(to).flags&(flagFocusable|flagTextInput) == 0 {
				to = e.firstFocusable(now.root)
			}
			e.setFocus(to, e.focusVisible)
		}
		// With nothing to go on in, it is where the layer would have it.
		if i := slices.Index(e.layers, s[1]); i >= 0 && i == e.topModal() && !slices.ContainsFunc(e.layers[i:], func(l *layer) bool { return e.within(e.focused, l.root) }) {
			e.focusInto(s[1])
		}
	}
	for _, p := range t.pairs {
		if p.was == e.pressed {
			e.pressed = p.now
			e.setState(p.now, statePressed, true)
		}
		if p.was == e.spaceHeld {
			e.spaceHeld = p.now
			e.setState(p.now, statePressed, true)
		}
		if p.was == e.countAt {
			e.countAt = p.now
		}
		for _, id := range e.carried {
			if *id == p.was {
				*id = p.now
			}
		}
	}
}

// carry has ids, held while handlers run, go over to what takes over from
// them if a handler has their part made anew, until the function it returns is
// called.
func (e *engine) carry(ids ...*nodeID) (done func()) {
	n := len(e.carried)
	e.carried = append(e.carried, ids...)
	return func() { e.carried = e.carried[:n] }
}

func (e *engine) widgetOf(id nodeID) any {
	if x := e.ext[id]; x != nil {
		return x.widget
	}
	return nil
}

func (t *takeover) of(was, now nodeID) takenOver {
	e := t.e
	n := e.n(was)
	p := takenOver{was: was, now: now, box: Rect{X: n.x, Y: n.y, W: n.w, H: n.h}, laid: n.laid, at: e.scrolled(was)}
	if transitionOf(e.style(now)) != nil && n.laid {
		look := *e.paintStyle(was)
		p.look = &look
	}
	return p
}

// pair pairs the elements in was with those in now, but for skip.
func (t *takeover) pair(was, now, skip nodeID) {
	e := t.e
	var old []nodeID
	for c := e.n(was).first; c != 0; c = e.n(c).next {
		if c != skip && e.n(c).flags&(flagRemoved|flagExiting) == 0 {
			old = append(old, c)
		}
	}
	if len(old) == 0 {
		return
	}
	at := 0
	place := map[nodeID]nodeID{}
	for c := e.n(now).first; c != 0; c = e.n(c).next {
		if e.n(c).flags&(flagRemoved|flagExiting) != 0 {
			continue
		}
		key, from := e.nodeKey(c), nodeID(0)
		if key != nil {
			for i, o := range old {
				if o != 0 && e.n(o).kind == e.n(c).kind && sameKey(e.nodeKey(o), key) {
					from, old[i] = o, 0
					break
				}
			}
		} else {
			for i := at; i < len(old); i++ {
				if o := old[i]; o != 0 && e.nodeKey(o) == nil && e.n(o).kind == e.n(c).kind {
					from, old[i], at = o, 0, i+1
					break
				}
			}
		}
		if from == 0 {
			continue
		}
		place[from] = c
		t.pairs = append(t.pairs, t.of(from, c))
		t.pair(from, c, 0)
	}
	if was == t.id || e.motion == nil || !e.hasExit {
		return // what is left at the top exits where it is
	}
	// What is left exits after what it followed.
	before := e.n(now).first
	for _, o := range old {
		if o == 0 {
			continue
		}
		for p := e.n(o).prev; p != 0; p = e.n(p).prev {
			if n := place[p]; n != 0 {
				before = e.n(n).next
				break
			}
		}
		if e.motion.wouldExit(e, o) {
			e.unlink(o)
			e.insert(now, o, before)
			e.depart(o)
		}
	}
}

// took reports whether something takes over from id.
func (t *takeover) took(id nodeID) bool {
	for _, p := range t.pairs {
		if p.was == id {
			return true
		}
	}
	return false
}

// follower returns what tells the element that goes on for id, wherever it is
// among the others now: what took over from it, or where nothing did, as with a
// list whose rows are not there yet, what is in its place in the innermost
// element around it that something took over from.
func (t *takeover) follower(id nodeID) func() nodeID {
	e := t.e
	now := map[nodeID]nodeID{t.id: t.id}
	for _, p := range t.pairs {
		now[p.was] = p.now
	}
	var steps []int
	for ; id != 0 && now[id] == 0; id = e.n(id).parent {
		steps = append(steps, e.indexOf(id))
	}
	in := now[id]
	if in == 0 {
		return nil
	}
	gen := e.n(in).gen
	return func() nodeID {
		if !e.alive(in, gen) {
			return 0
		}
		id := in
		for i := len(steps) - 1; i >= 0 && id != 0; i-- {
			id = e.childAt(id, steps[i])
		}
		return id
	}
}

// placed has what took over go on from where the elements before it were, once
// it is in their place.
func (t *takeover) placed() {
	e := t.e
	for _, p := range t.pairs {
		now := e.n(p.now)
		if now.flags&flagRemoved != 0 {
			continue
		}
		if now.flags&(flagEntering|flagMoving) != 0 {
			e.stopMotion(p.now)
		}
		if p.laid && now.kind != kindGroup {
			// It has been here: what changes from now on moves from there.
			now.x, now.y, now.w, now.h, now.laid = p.box.X, p.box.Y, p.box.W, p.box.H, true
		}
		if tr := transitionOf(e.style(p.now)); tr != nil && p.look != nil && !e.instant && tr.Animation.Duration >= 0 && e.motion != nil {
			e.motion.goOn(e, p.now, p.look, tr)
		}
		if p.at != nil {
			t.scroll(p.now, *p.at)
		}
	}
	// What is new in what stayed comes in.
	if e.motion == nil {
		return
	}
	for _, p := range t.pairs {
		if e.n(p.now).kind != kindGroup {
			t.enter(p.now)
		}
	}
}

func (t *takeover) enter(in nodeID) {
	e := t.e
	for c := e.n(in).first; c != 0; c = e.n(c).next {
		n := e.n(c)
		switch {
		case n.laid || n.flags&(flagExiting|flagRemoved|flagEntering) != 0:
		case n.kind == kindGroup:
			t.enter(c)
		default:
			if st := e.style(c); st.Enter != nil {
				e.motion.restyled(e, c, st, st)
			}
		}
	}
}

// scrolled is where the scroll container id is, nil for one at its start and
// for what scrolls nothing.
func (e *engine) scrolled(id nodeID) *scrolledTo {
	x := e.ext[id]
	if x == nil || x.scroll == &emptyScroll {
		return nil
	}
	left, top, maxX, maxY, rtl := e.scrollLimits(id)
	if rtl {
		left = maxX - left
	}
	if left == 0 && top == 0 {
		return nil
	}
	at := &scrolledTo{x: left, y: top}
	if x.scroll.followEnd && top >= maxY-1 {
		at.y = math.MaxFloat32
	}
	if rp, ok := x.scroll.virt.(rowPlacer); ok {
		at.row.i, at.row.off = rp.rowPlace()
		at.row.ok = true
	}
	return at
}

// scroll has the scroll container now start at at, unless a ScrollState of the
// app's says where.
func (t *takeover) scroll(now nodeID, at scrolledTo) {
	e := t.e
	all, _ := e.tracks.(*scrollTracks)
	if all == nil {
		all = &scrollTracks{e: e}
		e.tracks = all
	}
	var s *ScrollState
	for _, k := range all.states {
		if k.el.c != nil && k.el.c.e == e && k.el.node() == now {
			s = k
		}
	}
	if s == nil {
		s = &ScrollState{}
		s.signals().el = Element{c: t.c, id: now, gen: e.n(now).gen}
		all.states = append(all.states, s)
	} else if s.want {
		return
	}
	s.want, s.wantAt, s.wantA = true, [2]float32{at.x, at.y}, nil
	s.row, s.wantRow = at.row, at.row.ok
}
