package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

func rangedArea(t *testing.T, value string, width float32, ranges func(string) []TextRange) (*Tester, *TextAreaElement, *Signal[string]) {
	t.Helper()
	var area *TextAreaElement
	var s *Signal[string]
	tt := NewTester(func() {
		s = NewSignal(value)
		area = TextAreaBase(s).Lines(1, 20).TextRanges(func() []TextRange { return ranges(s.Get()) })
		area.Style(style.Width(width), style.FontSize(14), style.LineHeight(1.5)).Label("Input")
	}, 500, 400)
	tt.Frame()
	return tt, area, s
}

func about(a, b float32) bool { return math.Abs(float64(a-b)) < .6 }

func width(rs []Rect) (w float32) {
	for _, r := range rs {
		w += r.W
	}
	return w
}

// A range takes no room, or that of the app's chip, and the text goes on
// after it.
func TestTextRangeObjects(t *testing.T) {
	_, area, _ := rangedArea(t, "see $chip now", 400, func(string) []TextRange {
		return []TextRange{{Start: 4, End: 5, ObjectWidth: 80, ObjectHeight: 12, ObjectDescent: 4}, {Start: 5, End: 9, Hidden: true}}
	})
	chip, rest, after := area.RangeRects(4, 5), area.RangeRects(5, 9), area.RangeRects(9, 13)
	if len(chip) != 1 || !about(chip[0].W, 80) {
		t.Fatalf("the chip is at %v", chip)
	}
	if width(rest) > .1 {
		t.Fatalf("what the chip hides takes %v", rest)
	}
	if len(after) != 1 || !about(after[0].X, chip[0].X+80) {
		t.Fatalf("the text after the chip is at %v, the chip at %v", after, chip)
	}
	// Several runes share the room.
	_, area, _ = rangedArea(t, "abcd", 400, func(string) []TextRange { return []TextRange{{Start: 0, End: 4, ObjectWidth: 80, ObjectHeight: 12}} })
	if w := width(area.RangeRects(0, 4)); !about(w, 80) {
		t.Fatalf("four runes take %v, want 80", w)
	}
}

// A range in a larger font makes its row higher, and one in another family is
// as wide as text of it.
func TestTextRangeFonts(t *testing.T) {
	tt, area, s := rangedArea(t, "Head\nwiii", 400, func(string) []TextRange {
		return []TextRange{{Start: 0, End: 4, Size: 28, Weight: 700}, {Start: 5, End: 9, Font: "monospace", Italic: true}}
	})
	head, code := area.RangeRects(0, 4), area.RangeRects(5, 9)
	if len(head) != 1 || head[0].H < 28 || len(code) != 1 || !about(code[0].Y, head[0].Y+head[0].H) || code[0].H > 22 {
		t.Fatalf("the heading is at %v, the line under it at %v", head, code)
	}
	if w, i := width(area.RangeRects(5, 6)), width(area.RangeRects(6, 7)); !about(w, i) {
		t.Fatalf("w is %v wide and i %v in a monospaced font", w, i)
	}
	// What an input method composes goes on in the font it is typed in.
	area.Focus()
	area.SetTextSelection(4, 4)
	tt.Frame()
	tt.Compose("ing", 3)
	tt.Frame()
	if l := area.TrackLines().Get(); !about(l.Top(1), head[0].H) {
		t.Fatalf("the heading is %v high while an input method composes", l.Top(1))
	}
	if w := area.ed.layoutOf(0).Lines[0].Width - width(area.RangeRects(0, 4)); w < 28 {
		t.Fatalf("the three letters of the composition are %v wide", w)
	}
	tt.Compose("", 0)
	tt.Type("er")
	if s.Peek() != "Header\nwiii" {
		t.Fatalf("typed %q", s.Peek())
	}
}

// The rows of an item after its first start under its text.
func TestTextRangeHangs(t *testing.T) {
	text := "- " + strings.Repeat("words of an item ", 12) + "\nplain " + strings.Repeat("words ", 30)
	n := strings.Index(text, "\n")
	_, area, _ := rangedArea(t, text, 300, func(string) []TextRange {
		return []TextRange{{Start: 0, End: 1, Hang: 30, ObjectWidth: 30, ObjectHeight: 10}, {Start: 1, End: 2, Hidden: true}}
	})
	l := area.TrackLines().Get()
	rows := l.Rows(0)
	if len(rows) < 3 {
		t.Fatalf("the item takes rows %v", rows)
	}
	in := area.RangeRects(2, 3)[0].X
	for _, r := range rows[1:] {
		at := area.RangeRects(r, r+1)
		if len(at) != 1 || !about(at[0].X, in) {
			t.Fatalf("the row from %d starts at %v, the text of the item at %v", r, at, in)
		}
		// A press on its start puts the caret there.
		if got := area.ed.layoutOf(0).IndexAt(at[0].X+1, at[0].Y+at[0].H/2-l.Origin.Y); got != r {
			t.Fatalf("a press at the start of the row from %d goes to %d", r, got)
		}
	}
	for _, at := range area.RangeRects(0, n) {
		if at.X+at.W > 300.5 {
			t.Fatalf("a row goes to %v, out of the 300 of the area", at.X+at.W)
		}
	}
	for i, r := range l.Rows(1) {
		at := area.RangeRects(n+1+r, n+2+r)
		if !about(at[0].X, l.Origin.X) {
			t.Fatalf("row %d of the plain line starts at %v", i, at)
		}
	}
}

// Rows out of view have no place.
func TestRangeRectsInView(t *testing.T) {
	text := strings.Repeat("line\n", 100)
	tt, area, _ := rangedArea(t, text, 300, func(string) []TextRange { return nil })
	if got := area.RangeRects(0, 4); len(got) != 1 {
		t.Fatalf("the first line is at %v", got)
	}
	if got := area.RangeRects(5*90, 5*90+4); got != nil {
		t.Fatalf("a line out of view is at %v", got)
	}
	area.Focus()
	area.SetTextSelection(len(text), len(text))
	tt.Frame()
	tt.Frame()
	if got := area.RangeRects(0, 4); got != nil {
		t.Fatalf("the first line, scrolled away, is at %v", got)
	}
	if got := area.RangeRects(5*99, 5*99+4); len(got) != 1 {
		t.Fatalf("the last line is at %v", got)
	}
}

func TestTextKeySelection(t *testing.T) {
	tt, area, _ := rangedArea(t, "one $chip two", 300, func(string) []TextRange { return nil })
	area.OnTextKey(func(k TextKey) bool {
		if anchor, caret := k.Selection(); k.Key == KeyLeft && anchor == 9 && caret == 9 {
			k.SetSelection(4, 4)
			return true
		}
		return false
	})
	area.Focus()
	area.SetTextSelection(9, 9)
	tt.Frame()
	tt.Key(0, KeyLeft)
	if a, b := area.TextSelection(); a != 4 || b != 4 {
		t.Fatalf("the caret is at %d, %d", a, b)
	}
}

// A key that sets the text puts the caret into that text, also past the end of
// the one before.
func TestTextKeySelectionInNewText(t *testing.T) {
	tt, area, value := rangedArea(t, "- one", 300, func(string) []TextRange { return nil })
	area.OnTextKey(func(k TextKey) bool {
		if k.Key == KeyEnter {
			k.SetText("- one\n- ")
			k.SetSelection(8, 8)
			return true
		}
		return false
	})
	area.Focus()
	tt.Frame()
	tt.Key(0, KeyEnter)
	if a, b := area.TextSelection(); a != 8 || b != 8 {
		t.Fatalf("the caret is at %d, %d", a, b)
	}
	tt.Type("two")
	if got := value.Peek(); got != "- one\n- two" {
		t.Fatalf("typing on makes %q", got)
	}
}

// What an app paints behind the text goes along as the area scrolls, under
// the selection, also beside the area.
func TestDrawUnder(t *testing.T) {
	blue := style.RGB(0, 0, 250)
	text := strings.Repeat("line\n", 60)
	var area *TextAreaElement
	tt := NewTester(func() {
		area = TextAreaBase(NewSignal(text)).Lines(1, 5)
		area.Style(style.Width(200), style.Margin(0, 0, 0, 40), style.FontSize(14), style.LineHeight(1.5)).Label("Input")
		area.DrawUnder(func(p *Painter, r Rect) {
			at := area.LineRect(3)
			p.Fill(Rect{X: r.X - 20, Y: r.Y + at.Y, W: 10, H: at.H}, blue, 0)
		})
	}, 300, 300)
	tt.Frame()
	at := func() (y int) {
		img := tt.Image()
		for y := range 300 {
			if _, _, b, _ := img.At(25, y).RGBA(); b>>8 > 240 {
				if r, _, _, _ := img.At(25, y).RGBA(); r>>8 < 20 {
					return y
				}
			}
		}
		return -1
	}
	if y := at(); y != 63 {
		t.Fatalf("the mark of the fourth line is at %d, want 63", y)
	}
	tt.Scroll(Point{X: 100, Y: 50}, 0, 30)
	tt.Frame()
	if y, want := at(), int(area.LineRect(3).Y); y != want || want >= 63 {
		t.Fatalf("after a scroll the mark is at %d, the line at %d", y, want)
	}
}
