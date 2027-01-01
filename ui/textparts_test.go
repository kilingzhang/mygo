package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// The texts of an element in a Selectable container are those its selection
// takes, and a part of one tells where it shows.
func TestSelectableTextsAndRects(t *testing.T) {
	var all, first, outside Element
	var scroll ScrollState
	tt := NewTester(func() {
		outside = Text("Outside")
		all = ScrollView().Style(style.Height(60)).TrackScroll(&scroll).Selectable()
		all.Children(func() {
			first = Column()
			first.Children(func() {
				Text("One one")
				Button("Not text")
				Text("Two")
			})
			Text("Three").Style(style.Height(200))
		})
	}, 300, 200)

	names := func(el Element) (out []string) {
		for _, p := range el.SelectableTexts() {
			if p.Start != 0 || p.End != len([]rune(p.Text)) {
				t.Errorf("%q from %d to %d", p.Text, p.Start, p.End)
			}
			out = append(out, p.Text)
		}
		return out
	}
	if got := names(first); len(got) != 2 || got[0] != "One one" || got[1] != "Two" {
		t.Errorf("a part of the container has %q", got)
	}
	if got := names(all); len(got) != 3 {
		t.Errorf("the container has %q", got)
	}
	if got := names(outside); got != nil {
		t.Errorf("a text outside has %q", got)
	}

	one := first.SelectableTexts()[0]
	one.Start, one.End = 4, 7
	box, _ := tt.Find("One one")
	rects := one.Rects()
	if len(rects) != 1 || rects[0].X <= box.X || rects[0].X+rects[0].W > box.X+box.W+1 || rects[0].Y < box.Y-1 || rects[0].H <= 0 {
		t.Fatalf("the second word of %v is at %v", box, rects)
	}
	before := rects[0]
	scroll.ScrollTo(0, 6)
	tt.Frame()
	if rects := one.Rects(); len(rects) != 1 || rects[0].Y != before.Y-6 || rects[0].H != before.H {
		t.Errorf("scrolled by 6, %v is at %v", before, rects)
	}
	if rects := one.ShownRects(); len(rects) != 1 || rects[0].Y != all.Bounds().Y || rects[0].Y+rects[0].H != before.Y+before.H-6 {
		t.Errorf("scrolled by 6, %v shows at %v", before, rects)
	}
	scroll.ScrollTo(0, 100)
	tt.Frame()
	if rects := one.Rects(); len(rects) != 1 || rects[0].Y != before.Y-100 {
		t.Errorf("scrolled away, %v is at %v", before, rects)
	}
	if rects := one.ShownRects(); rects != nil {
		t.Errorf("scrolled away, it shows at %v", rects)
	}
}

// ClearSelection ends the selection, for its readers too.
func TestClearSelection(t *testing.T) {
	var box Element
	parts := -1
	tt := NewTester(func() {
		box = Column().Selectable()
		box.Children(func() { Text("Some words here") })
		Effect(func() { parts = len(box.SelectedTexts()) })
	}, 300, 200)
	tt.ClickAt(textAt(t, tt, "Some words here", 2))
	tt.Key(Cmd, KeyA)
	if parts != 1 {
		t.Fatalf("selected %d parts", parts)
	}
	box.ClearSelection()
	tt.Frame()
	if parts != 0 || len(box.SelectedTexts()) != 0 {
		t.Errorf("cleared, %d parts are selected", parts)
	}
	if wholeSelected(t, tt, "Some words here") {
		t.Error("the text still shows selected")
	}
}

// The selection of a text area has a direction.
func TestTextAnchorCaret(t *testing.T) {
	text := NewSignal("one two")
	var area *TextAreaElement
	tt := NewTester(func() { area = TextArea(text) }, 200, 100)
	area.Focus()
	area.SetTextSelection(5, 2)
	tt.Frame()
	if anchor, caret := area.TextAnchorCaret(); anchor != 5 || caret != 2 {
		t.Errorf("selected from 5 back to 2, it is from %d to %d", anchor, caret)
	}
}
