package ui

import (
	"strings"
	"unicode/utf8"
)

// rowTeller is a list that tells the texts of the rows it has not made
// (RowText), which Select All then selects without making them.
type rowTeller interface {
	// tells reports whether it does.
	tells() bool
	// tell goes through the rows in order: made gets the node of one that
	// is made, told the texts of another.
	tell(made func(row nodeID), told func(texts []string))
}

// RowText tells the texts a row has, in their order, for a row that is not
// made: Select All in a Selectable list, or in a Selectable container
// around it, then selects the rows out of view too, however many there
// are, and Copy copies them, as a long document's or a log's. Rows coming
// into view show the selection. Without it, only the rows made are
// selected. Return the text of each Text and RichText in the row that is
// not Unselectable, none for a row without any.
//
//	ui.List(app.lines, Line.ID, app.line).
//		RowText(func(l Line) []string { return []string{l.Text} }).
//		Selectable()
func (l *ListElement[T, K]) RowText(fn func(item T) []string) *ListElement[T, K] {
	l.v.texts = fn
	return l
}

func (v *virtual[T, K]) tells() bool { return v.texts != nil }

func (v *virtual[T, K]) tell(made func(row nodeID), told func(texts []string)) {
	for i := range v.n {
		item := v.at(i)
		if r := v.rows[v.keyOf(item)]; r != nil && r.i == i {
			made(r.node)
		} else {
			told(v.texts(item))
		}
	}
}

// allRows returns the rows to keep while all the texts around the list are
// selected: none for a list that tells the texts of the others, else those
// made.
func (v *virtual[T, K]) allRows() (int, int, bool) {
	if v.texts != nil {
		return 0, 0, false
	}
	first, last := -1, -1
	for _, r := range v.rows {
		if r.i < 0 || r.i >= v.n {
			continue
		}
		if first < 0 || r.i < first {
			first = r.i
		}
		last = max(last, r.i)
	}
	return first, last, first >= 0
}

// tellerOf returns the list id is, if it tells the texts of its rows.
func (e *engine) tellerOf(id nodeID) rowTeller {
	x := e.ext[id]
	if x == nil {
		return nil
	}
	if v, ok := x.scroll.virt.(rowTeller); ok && v.tells() {
		return v
	}
	return nil
}

// tells reports whether a list in the container tells the texts of its
// rows.
func (sc *selScope) tells() bool {
	found := false
	sc.walk(sc.id, func(nodeID) {}, func(rowTeller) { found = true })
	return found
}

// allBounds returns the ends of the texts that are made, as all are
// selected.
func (sc *selScope) allBounds() (a, b textPoint, selected bool) {
	list := sc.list()
	if len(list) == 0 {
		return textPoint{}, textPoint{}, false
	}
	last := list[len(list)-1]
	return textPoint{list[0], 0}, textPoint{last, sc.runes(last)}, true
}

// allParts returns all the texts, with those of the rows that are not
// made.
func (sc *selScope) allParts() []SelectedText {
	var out []SelectedText
	text := func(id nodeID) { out = append(out, sc.part(id, 0, sc.runes(id))) }
	var rows func(v rowTeller)
	rows = func(v rowTeller) {
		v.tell(func(row nodeID) { sc.walk(row, text, rows) }, func(texts []string) {
			for _, s := range texts {
				out = append(out, SelectedText{Text: s, End: utf8.RuneCountInString(s)})
			}
		})
	}
	sc.walk(sc.id, text, rows)
	return out
}

// leaveAll takes the texts that are made for the selection, as an end of
// it is to move while all are selected.
func (sc *selScope) leaveAll() {
	if sc.all {
		sc.anchor, sc.caret, _ = sc.allBounds()
		sc.all = false
	}
}

// checkAll is check while all the texts are selected: rows come and go as
// their list scrolls, and the selection ends only as a text that stays
// becomes another.
func (sc *selScope) checkAll() {
	e := sc.e
	for _, p := range sc.shown {
		if id := p.Element.node(); id != 0 && e.texts[id] != p.Text && !strings.HasPrefix(e.texts[id], p.Text) {
			sc.drop()
			return
		}
	}
	made := sc.madeParts()
	same := len(made) == len(sc.shown)
	for i := 0; same && i < len(made); i++ {
		same = made[i] == sc.shown[i]
	}
	if !same {
		sc.show(made)
	}
}

// selectRow shows the selection in a row that list makes while all the
// texts around it are selected, for the frame that first shows it.
func (e *engine) selectRow(list, row nodeID) {
	for id := list; id != 0; id = e.n(id).parent {
		sc := e.ext[id].scoped()
		if sc == nil {
			continue
		}
		if sc.off || !sc.all {
			return
		}
		sc.walk(row, func(text nodeID) {
			tn := e.textNode(text)
			tn.scope = sc.id
			tn.sa, tn.sb = 0, sc.runes(text)
			sc.shown = append(sc.shown, sc.part(text, 0, tn.sb))
		}, nil)
		sc.listed = -1
		return
	}
}
