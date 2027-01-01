package ui

// What a list shows at its top stays there as its width changes. The view
// keeps its place by a row and how far that one's top is above it, which
// says where a reader is in rows of a line or two. In one much higher than
// the view, as a long answer in a chat, text breaking into other lines
// carries what was read out of view: there it is the paragraph at the top
// that stays, as browsers anchor the scroll to an element.

// readPart is what a list showed at its top: the innermost element there,
// how much of it was above the top, below 0 where it starts below it, and
// how high it was.
type readPart struct {
	node        nodeID
	gen         uint32
	above, high float64
}

// readPart returns what row, whose top is off above the top of the view,
// shows there, as the last layout left it, or none in a row that starts in
// view.
func (e *engine) readPart(row nodeID, off float64) (readPart, bool) {
	top := e.absRect(row).Y
	at, high := row, float64(e.n(row).h)
	above := off
	if off <= 0 || off >= high {
		return readPart{}, false
	}
	for {
		next, nextAbove, nextHigh := nodeID(0), 0.0, 0.0
		var look func(nodeID)
		look = func(id nodeID) {
			for c := e.n(id).first; c != 0 && next == 0; c = e.n(c).next {
				n := e.n(c)
				switch {
				case n.flags&(flagHidden|flagRemoved|flagExiting) != 0:
				case n.kind == kindGroup:
					look(c)
				case !n.laid || n.h <= 0 || e.style(c).outOfFlow():
				default:
					r := e.absRect(c)
					// One that ends above the view is read.
					if y := off - float64(r.Y-top); y < float64(r.H) {
						next, nextAbove, nextHigh = c, y, float64(r.H)
					}
				}
			}
		}
		look(at)
		if next == 0 {
			break
		}
		at, above, high = next, nextAbove, nextHigh
		if above <= 0 {
			break // it starts in view
		}
	}
	return readPart{node: at, gen: e.n(at).gen, above: above, high: high}, at != row
}

// readOff returns how far above the view's top the top of row is, laid out
// anew, for the part p of it to show there as it did, and false when it
// went. In the middle of a paragraph it is as far through it as it was.
func (e *engine) readOff(row nodeID, p readPart) (float64, bool) {
	if !e.alive(p.node, p.gen) || !e.within(p.node, row) || !e.shown(p.node) {
		return 0, false
	}
	r := e.absRect(p.node)
	above := p.above
	if above > 0 && p.high > 0 {
		above *= float64(r.H) / p.high
	}
	return max(float64(r.Y-e.absRect(row).Y)+above, 0), true
}

// reading is what the view shows at its top, as the last layout left it: of
// the row there, which becomes its anchor in place of one the view scrolled
// past. There is none in rows of one height, nor while the view is on its
// way to another place.
func (v *virtual[T, K]) reading() (readPart, bool) {
	if !v.laid || v.fixed > 0 || !v.keyed || v.stale || v.held != nil || v.upLeft != 0 || v.want >= 0 {
		return readPart{}, false
	}
	i, off := v.anchor, v.off
	for i < v.n-1 && off >= v.height(i)+float64(v.gap) {
		off -= v.height(i) + float64(v.gap)
		i++
	}
	row := v.rows[v.keyOf(v.at(i))]
	if row == nil || row.i != i {
		return readPart{}, false
	}
	p, ok := v.e.readPart(row.node, off)
	if ok {
		v.anchor, v.off, v.anchorKey = i, off, row.key
	}
	return p, ok
}

// keepRead puts the view where the part p of its anchor shows as it did,
// at the width the rows have now.
func (v *virtual[T, K]) keepRead(p readPart) {
	row := v.row(v.anchor)
	if row == nil || !v.e.within(p.node, row.node) {
		return
	}
	v.e.arrange(row.node, v.rowWidth(), v.size(row))
	if off, ok := v.e.readOff(row.node, p); ok {
		v.off = off
	}
}
