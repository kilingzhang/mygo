package ui

// SelectableTexts returns the texts of the element that the selection of a
// Selectable container takes, each whole, in the order they were built: those
// of the container itself, or of an element inside it, as one message of a
// chat. Joined, they are the text an app finds a passage in, and its ranges
// over them, cut to the passage, tell where it is (SelectedText.Rects). It
// does not track them.
func (el Element) SelectableTexts() []SelectedText {
	id := el.node()
	if id == 0 {
		return nil
	}
	e := el.c.e
	sc := e.ext[id].scoped()
	if sc == nil {
		sc = e.selScopeAround(id)
	}
	if sc == nil || sc.off {
		return nil
	}
	var out []SelectedText
	add := func(id nodeID) { out = append(out, sc.part(id, 0, sc.runes(id))) }
	if e.n(id).kind == kindText {
		add(id)
		return out
	}
	sc.walk(id, add, nil)
	return out
}

// ClearSelection selects nothing in a Selectable container, as once the app
// has used what was selected: quoted it, say.
func (el Element) ClearSelection() {
	id := el.node()
	if id == 0 {
		return
	}
	if sc := el.c.e.ext[id].scoped(); sc != nil && !sc.off {
		if _, _, selected := sc.bounds(); selected || len(sc.shown) > 0 {
			sc.drop()
		}
	}
}

// Rects returns where the runes of the part are in the window, in DIPs, a
// rectangle for each line of them, as the selection is painted, those out of
// view too: for a Draw that marks a passage, under its words as the text
// scrolls. It does not track them.
func (t SelectedText) Rects() []Rect { return t.rects(false) }

// ShownRects is Rects less what the window does not show of them, scrolled or
// clipped away: an app puts what it offers for a selection beside them, and
// nothing while there are none.
func (t SelectedText) ShownRects() []Rect { return t.rects(true) }

func (t SelectedText) rects(shown bool) []Rect {
	id := t.Element.node()
	if id == 0 || t.Element.c.e.n(id).kind != kindText || t.Start >= t.End {
		return nil
	}
	e := t.Element.c.e
	sc := selScope{e: e, el: t.Element, id: id}
	lay, x, y := sc.layout(id)
	n := len(lay.Runes)
	var out []Rect
	for _, r := range lay.Selection(min(t.Start, n), min(t.End, n)) {
		at := e.posedRect(id, Rect{x + r.X, y + r.Y, r.W, r.H})
		if shown {
			at = at.Intersect(e.shownClip(id))
		}
		if at.W > 0 && at.H > 0 {
			out = append(out, at)
		}
	}
	return out
}

// TextAnchorCaret returns where the selection of the text area began and where
// its caret stands, the one or the other first in the text, as TextSelection
// does not tell: for an app that moves an end of it and leaves it the direction
// it is made in. It reads no signal.
func (t *TextAreaElement) TextAnchorCaret() (anchor, caret int) {
	return t.ed.anchor, t.ed.caret
}
