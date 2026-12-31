package ui

// Hovering returns whether the pointer is over the element, as OnHover tells it:
// for what changes with it and is no style of the element (style.Hover) nor of
// what is inside it (style.GroupHover), as a button that shows as the pointer is
// over a row:
//
//	over := row.Hovering()
//	ui.Show(over.Get, func() { closeButton(tab) })
//
// Asked again it returns the same reader. No handler of the app runs as it
// changes (AfterHandlers).
func (el Element) Hovering() Reader[bool] {
	id := el.node()
	if id == 0 {
		return NewSignal(false)
	}
	e := el.c.e
	m := e.x(id).moreOf()
	if m.over == nil {
		m.over = NewSignal(false)
		e.n(id).flags |= flagHovers
		e.hitDirty = true
	}
	return m.over
}

// Pressing returns whether the element is pressed, as OnPress tells it: for what
// changes with it and is no style of the element (style.Pressed) nor of what is
// inside it (style.GroupPressed). Asked again it returns the same reader. No
// handler of the app runs as it changes (AfterHandlers).
func (el Element) Pressing() Reader[bool] {
	id := el.node()
	if id == 0 {
		return NewSignal(false)
	}
	e := el.c.e
	m := e.x(id).moreOf()
	if m.down == nil {
		m.down = NewSignal(false)
		e.n(id).flags |= flagClickable
		e.hitDirty = true
	}
	return m.down
}

// tellHover tells what follows it that the pointer came over id, or left it.
func (e *engine) tellHover(id nodeID, in bool) {
	x := e.ext[id]
	if x == nil {
		return
	}
	if over := x.more.over; over != nil {
		e.handleFrame(func() { over.Set(in) })
	}
	if fn := x.more.onHover; fn != nil {
		e.handle(func() { fn(in) })
	}
}
