package markdown

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// What Around makes stands with each block from the start of a reply on, and
// what comes to it later leaves the block itself as it was made.
func TestAroundABlock(t *testing.T) {
	src, done := ui.NewSignal("One par"), ui.NewSignal(false)
	under, instead := ui.NewSignal(false), ui.NewSignal(false)
	made := 0
	o := &Options{
		Reveal: &Reveal{Unit: AtOnce, Fade: -1},
		Block: func(d *parser.Document, i int) bool {
			if d.Block(i).Kind == parser.CodeBlock {
				ui.Text("a card")
				return true
			}
			return false
		},
		Around: func(d *parser.Document, at func() int, own func()) {
			b := d.Block(at())
			if b.Kind != parser.Paragraph {
				own()
				return
			}
			start := b.Start
			ui.Show(func() bool { return !instead.Get() }, own)
			ui.Show(under, func() {
				View("beneath "+strings.Repeat("x", start+1), &Options{ShareSelection: true})
			})
		},
		Text: func(*TextView) { made++ },
	}
	tt := ui.NewTester(func() { Stream(src, done, o).Style(style.Width(400)) }, 400, 400)
	defer tt.Close()
	src.Set("One paragraph.\n\n- a point\n\n```go\nx\n```\n")
	tt.Frame()
	done.Set(true)
	tt.Frame()
	first, _ := tt.Find("One paragraph.")
	point, ok := tt.Find("a point")
	if !ok || !tt.HasText("a card") || tt.HasText("beneath x") {
		t.Fatalf("before: %q", tt.Texts())
	}
	n := made
	under.Set(true)
	tt.Frame()
	beneath, ok := tt.Find("beneath x")
	if !ok || !tt.HasText("beneath "+strings.Repeat("x", 19)) || made != n {
		t.Fatalf("translated: %q, %d texts made", tt.Texts(), made)
	}
	if now, _ := tt.Find("One paragraph."); now != first || beneath.Y < first.Y+first.H {
		t.Errorf("the paragraph went from %v to %v, its translation is at %v", first, now, beneath)
	}
	if now, _ := tt.Find("a point"); now.Y <= point.Y || now.X != point.X {
		t.Errorf("the point went from %v to %v", point, now)
	}
	instead.Set(true)
	tt.Frame()
	if tt.HasText("One paragraph.") || !tt.HasText("beneath x") {
		t.Errorf("in its place: %q", tt.Texts())
	}
	instead.Set(false)
	tt.Frame()
	if now, _ := tt.Find("One paragraph."); now != first {
		t.Errorf("the paragraph came back at %v, it was at %v", now, first)
	}
}

// What is made around a block follows it as the text is another, though the
// block stays where it was.
func TestAroundFollowsItsBlock(t *testing.T) {
	src := ui.NewSignal("First.\n\nSecond.\n")
	tt := ui.NewTester(func() {
		View(src, &Options{Around: func(d *parser.Document, at func() int, own func()) {
			own()
			ui.Text(func() string { return "about " + parser.PlainText(d.Inlines(at())) })
		}})
	}, 400, 400)
	defer tt.Close()
	src.Set("First.\n\nA new one.\n\nSecond.\n")
	tt.Frame()
	for _, text := range []string{"about First.", "about A new one.", "about Second."} {
		if !tt.HasText(text) {
			t.Errorf("%q is missing from %q", text, tt.Texts())
		}
	}
	src.Set("Second.\n")
	tt.Frame()
	if !tt.HasText("about Second.") || tt.HasText("about First.") {
		t.Errorf("with one left: %q", tt.Texts())
	}
}
