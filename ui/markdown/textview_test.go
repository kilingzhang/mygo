package markdown

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestTextView(t *testing.T) {
	src := "# Head\n\nSay *hello* to [Ada](https://a.b) &amp; `code` with $x$\n\n> - item one\n\n```go\nfunc a() {\n\tb()\n}\n```\n\n| a | b |\n|---|---|\n| one | two |\n"
	text := ui.NewSignal(src)
	var views []*TextView
	objects := map[int]bool{}
	o := &Options{
		Text: func(v *TextView) {
			views = append(views, v)
			v.DrawObject = func(_ *ui.Painter, src int, draw func()) { objects[src] = true; draw() }
		},
		InlineMath: func(string, float32) (InlineObject, bool) {
			return InlineObject{Width: 10, Height: 10, Draw: func(p *ui.Painter, r ui.Rect) { p.Fill(r, style.RGB(0, 0, 0), 0) }}, true
		},
		LinkIcon: func(string, float32) (InlineObject, bool) {
			return InlineObject{Width: 10, Height: 10, Draw: func(p *ui.Painter, r ui.Rect) { p.Fill(r, style.RGB(0, 0, 0), 0) }}, true
		},
	}
	tt := ui.NewTester(func() {
		Stream(text, false, &Options{Extensions: parser.Default | parser.ExtDollarMath, Text: o.Text, InlineMath: o.InlineMath, LinkIcon: o.LinkIcon, Reveal: &Reveal{Unit: AtOnce, Fade: -1}})
	}, 500, 700)
	tt.Frame()
	letters := func(v *TextView) (shown string, from []int) {
		v.DrawText(func(_ *ui.Painter, t *ui.TextPainting) {
			shown = string(t.Layout.Runes)
			t.Paint(nil)
		})
		tt.Frame()
		return shown, v.Sources(nil)
	}
	kinds := map[parser.Kind]int{}
	for _, v := range views {
		kinds[v.Kind]++
		shown, from := letters(v)
		runes := []rune(shown)
		if len(runes) != len(from) {
			t.Errorf("%q has %d runes and %d sources", shown, len(runes), len(from))
			continue
		}
		start, end := v.Range()
		for i, at := range from {
			if at < start || at > end {
				t.Errorf("%q: rune %d is from %d, its block is %d to %d", shown, i, at, start, end)
			}
			switch runes[i] {
			case '\uFFFC', '\u2060', '&', ' ', '\n', '\t':
			default:
				if !strings.HasPrefix(src[at:], string(runes[i])) {
					t.Errorf("%q: %q is from %q", shown, runes[i], src[at:min(at+4, len(src))])
				}
			}
		}
	}
	if kinds[parser.Heading] != 1 || kinds[parser.Paragraph] != 2 || kinds[parser.CodeBlock] != 1 || kinds[parser.TableCell] != 4 {
		t.Errorf("texts of kinds %v", kinds)
	}
	if !objects[strings.Index(src, "[Ada")] || !objects[strings.Index(src, "$x$")] || len(objects) != 2 {
		t.Errorf("objects from %v", objects)
	}

	// More of the text: the same views, which follow it.
	n := len(views)
	text.Set(src + "\nMore")
	tt.Frame()
	text.Set(src + "\nMore of it")
	tt.Frame()
	if len(views) != n+1 {
		t.Fatalf("%d texts made, not one", len(views)-n)
	}
	if shown, from := letters(views[n]); shown != "More of it" || from[9] != len(src)+10 {
		t.Errorf("shows %q from %v", shown, from)
	}
}
