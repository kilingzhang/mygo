package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

func tellRow(i int) string { return fmt.Sprintf("Row %03d", i) }

func rowsUpTo(n int) string {
	var out []string
	for i := range n {
		out = append(out, tellRow(i))
	}
	return strings.Join(out, "\n")
}

// wholeSelected reports whether the text s, on screen, shows all selected.
func wholeSelected(t *testing.T, tt *Tester, s string) bool {
	t.Helper()
	for id := range tt.e.nodes {
		if id := nodeID(id); tt.e.n(id).kind == kindText && tt.e.n(id).flags&flagRemoved == 0 && tt.e.texts[id] == s {
			tn, ok := tt.e.ext[id].widgetOf().(*textNode)
			return ok && tn.sa == 0 && tn.sb == len([]rune(s))
		}
	}
	t.Fatalf("no text %q", s)
	return false
}

// Select All in a list that tells its rows' texts takes all of them, makes
// none for it, and holds as the list scrolls.
func TestSelectAllTakesRowsNotMade(t *testing.T) {
	made := 0
	var scroll ScrollState
	tt := NewTester(func() {
		List(ints(1000), self, func(i int, r ListRow) {
			made++
			Text(tellRow(i))
		}).RowText(func(i int) []string { return []string{tellRow(i)} }).
			RowHeight(20).Style(style.Height(100)).TrackScroll(&scroll).Selectable()
	}, 300, 200)
	tt.ClickAt(textAt(t, tt, tellRow(1), 2))
	before := made
	tt.Key(Cmd, KeyA)
	if made != before {
		t.Errorf("selecting all made %d rows", made-before)
	}
	want := rowsUpTo(1000)
	if got := copied(tt); got != want {
		t.Fatalf("copied %d bytes, want %d", len(got), len(want))
	}
	scroll.ScrollTo(0, 10000)
	tt.Frame()
	if !tt.HasText(tellRow(502)) {
		t.Fatalf("scrolled to %q", tt.Texts())
	}
	if !wholeSelected(t, tt, tellRow(502)) {
		t.Error("a row coming into view does not show the selection")
	}
	if got := copied(tt); got != want {
		t.Errorf("scrolled, copied %d bytes, want %d", len(got), len(want))
	}
	if made > 100 {
		t.Errorf("made %d rows", made)
	}
	// Shift and an arrow go on from the rows made.
	tt.Key(Shift, KeyLeft)
	if got := copied(tt); len(got) >= len(want) || !strings.Contains(got, tellRow(502)) {
		t.Errorf("Shift+Left copied %q", got)
	}
	// A click ends it.
	tt.Key(Cmd, KeyA)
	tt.ClickAt(textAt(t, tt, tellRow(502), 2))
	if wholeSelected(t, tt, tellRow(503)) {
		t.Error("a click left the rows selected")
	}
	if got := copied(tt); len(got) >= len(want) {
		t.Error("a click left all selected")
	}
}

// Select All around a list takes the texts beside it too, in their order,
// and none that a row keeps out.
func TestSelectAllAroundAListTellingItsRows(t *testing.T) {
	var col Element
	tt := NewTester(func() {
		col = Column().Selectable().Children(func() {
			Text("Before")
			List(ints(200), self, func(i int, r ListRow) {
				Row().Children(func() {
					Textf("%d", i).Unselectable()
					if i%2 == 0 {
						Text(tellRow(i))
					}
				})
			}).RowText(func(i int) []string {
				if i%2 == 0 {
					return []string{tellRow(i)}
				}
				return nil
			}).RowHeight(20).Style(style.Height(100))
			Text("After")
		})
	}, 300, 300)
	tt.ClickAt(textAt(t, tt, "Before", 2))
	tt.Key(Cmd, KeyA)
	var want []string
	for i := 0; i < 200; i += 2 {
		want = append(want, tellRow(i))
	}
	if got := copied(tt); got != "Before\n"+strings.Join(want, "\n")+"\nAfter" {
		t.Fatalf("copied %q", got)
	}
	parts := col.SelectedTexts()
	if len(parts) != 102 || parts[0].Element == (Element{}) || parts[90].Element != (Element{}) || parts[90].Text != tellRow(178) {
		t.Errorf("the selection has %d texts", len(parts))
	}
}

// A text that becomes another ends the selection, as it does one of a part
// of the texts.
func TestSelectAllEndsAsATextChanges(t *testing.T) {
	name := NewSignal("first")
	tt := NewTester(func() {
		List(ints(100), self, func(i int, r ListRow) {
			if i == 0 {
				Text(name)
				return
			}
			Text(tellRow(i))
		}).RowText(func(i int) []string { return []string{tellRow(i)} }).
			RowHeight(20).Style(style.Height(100)).Selectable()
	}, 300, 200)
	tt.ClickAt(textAt(t, tt, tellRow(1), 2))
	tt.Key(Cmd, KeyA)
	if !wholeSelected(t, tt, tellRow(2)) {
		t.Fatal("nothing is selected")
	}
	name.Set("first and more")
	tt.Frame()
	if !wholeSelected(t, tt, tellRow(2)) {
		t.Error("text added at its end ended the selection")
	}
	name.Set("another")
	tt.Frame()
	tt.Frame()
	if wholeSelected(t, tt, tellRow(2)) {
		t.Error("the selection holds over another text")
	}
}
