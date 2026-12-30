package ui

import "github.com/egoist/mygo/style"

// ScrollableAt reports whether something at p, in the window's DIPs, scrolls
// along axis and has more to show than its room, whether or not it is at an
// end: a window that takes sideways gestures for itself, as to fold a sidebar
// away, leaves those over a wide table to the table.
func (c *Context) ScrollableAt(p Point, axis style.Axis) bool {
	e := c.e
	for id := e.aroundDisabled(e.scrollHit(p)); id != 0; id = e.n(id).parent {
		xe := e.ext[id]
		if xe == nil {
			continue
		}
		_, _, maxX, maxY, _ := e.scrollLimits(id)
		st := e.style(id)
		if axis == style.Horizontal && maxX > 0 && (st.Overflow == style.ScrollX || st.Overflow == style.ScrollBoth) ||
			axis == style.Vertical && maxY > 0 && (virtualList(xe) != nil || st.Overflow == style.Scroll || st.Overflow == style.ScrollBoth) {
			return true
		}
	}
	return false
}
