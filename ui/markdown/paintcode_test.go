package markdown

import (
	"bytes"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Code painted up to a byte of the source shows what comes before it and no
// more, keeps the room of all of it, and once all shows looks like any code:
// with tabs, letters of several bytes and the box before a color in it.
func TestPaintCodeUpTo(t *testing.T) {
	src := "```css\na { color: #ff0000 }\n\tb { width: 1px } /* 宽度 */\nc { color: #00ff00 }\n```\n"
	front, builds := 0, 0
	view := func(paint bool) *ui.Tester {
		o := &Options{Reveal: &Reveal{Unit: AtOnce, Fade: -1}}
		if paint {
			o.Reveal.PaintCodeUpTo(0, func(p *ui.Painter) int {
				p.After(10 * time.Millisecond)
				return front
			})
		}
		return ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Fill().Background(ui.RGB(255, 255, 255)).Children(func() { Stream(c, src, o) })
		}, 420, 200)
	}
	dark := func(img *image.RGBA) (n int) {
		for i := 0; i < len(img.Pix); i += 4 {
			if int(img.Pix[i])+int(img.Pix[i+1])+int(img.Pix[i+2]) < 500 {
				n++
			}
		}
		return n
	}
	tt := view(true)
	before, was := builds, dark(tt.Image())
	for _, upTo := range []string{"a {", "ff0000 }", "\tb", "宽度", "c {", "```\n"} {
		front = strings.LastIndex(src, upTo) + len(upTo)
		tt.Advance(10 * time.Millisecond)
		now := dark(tt.Image())
		if now <= was {
			t.Errorf("up to %q: %d dark pixels, %d before", upTo, now, was)
		}
		was = now
	}
	if builds != before {
		t.Errorf("showing more of the code built the view %d times", builds-before)
	}
	if want := view(false).Image(); !bytes.Equal(tt.Image().Pix, want.Pix) {
		t.Error("the code all shown looks unlike other code")
	}
}
