package ui

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// inkIn counts the pixels of img in r that are not white, and how dark the
// darkest is.
func inkIn(img *image.RGBA, r image.Rectangle) (n int, darkest uint8) {
	darkest = 255
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			v := min(c.R, c.G, c.B)
			if v < 250 {
				n++
			}
			darkest = min(darkest, v)
		}
	}
	return n, darkest
}

func TestDrawText(t *testing.T) {
	var look func(rune int, g *GlyphLook)
	var font Font
	paint := func(p *Painter, tp *TextPainting) {
		font = tp.Font(8)
		tp.Paint(look)
	}
	var plain, rich Element
	view := func(draw bool) func() {
		return func() {
			Column().Style(style.Background(style.RGB(255, 255, 255)), style.TextColor(style.RGB(0, 0, 0)), style.FontSize(20)).Children(func() {
				plain = Text("Hello there")
				rich = RichText(func() {
					Text("Hello ")
					Text("code").Style(style.Background(style.RGB(200, 0, 0)), style.Radius(3), style.FontWeight(style.Bold))
				})
				if draw {
					plain.DrawText(paint)
					rich.DrawText(paint)
				}
			})
		}
	}
	was := NewTester(view(false), 300, 120)
	want := was.Image()
	tt := NewTester(view(true), 300, 120)
	got := tt.Image()
	if string(got.Pix) != string(want.Pix) {
		t.Error("a text painting itself looks otherwise")
	}
	if font.Weight != int(style.Bold) || font.Size != 20 {
		t.Errorf("the font of the code is %+v", font)
	}

	look = func(rune int, g *GlyphLook) {
		if rune >= 6 {
			g.Color = style.Transparent
		}
	}
	plain.Repaint()
	rich.Repaint()
	tt.Frame()
	img := tt.Image()
	for _, el := range []Element{plain, rich} {
		b := el.Bounds()
		x := int(b.X + 58)
		if n, _ := inkIn(img, image.Rect(int(b.X), int(b.Y), x-6, int(b.Y+b.H))); n == 0 {
			t.Error("the letters left alone are gone")
		}
		if n, _ := inkIn(img, image.Rect(x, int(b.Y), 300, int(b.Y+b.H))); n > 0 {
			t.Errorf("%d pixels of letters without a color, or of the background of their run", n)
		}
	}

	// Half there, moved down, and a shadow alone.
	look = func(_ int, g *GlyphLook) { g.DY = 6 }
	plain.Repaint()
	tt.Frame()
	b := plain.Bounds()
	top := image.Rect(int(b.X), int(b.Y), 300, int(b.Y)+11)
	still, _ := inkIn(want, top)
	if n, _ := inkIn(tt.Image(), top); n >= still {
		t.Errorf("%d pixels at the top of letters moved down, %d before", n, still)
	}
	look = func(_ int, g *GlyphLook) { g.Shadow, g.Blur, g.Color = g.Color.Alpha(.6), 5, style.Transparent }
	plain.Repaint()
	tt.Frame()
	n, dark := inkIn(tt.Image(), image.Rect(int(b.X), int(b.Y), 300, int(b.Y+b.H)))
	if n == 0 || dark < 100 {
		t.Errorf("a blurred shadow has %d pixels, the darkest %d", n, dark)
	}
}

func TestDrawTextFrames(t *testing.T) {
	painted, other := 0, 0
	on := true
	tt := NewTester(func() {
		Column().Children(func() {
			Text("moving").DrawText(func(p *Painter, tp *TextPainting) {
				painted++
				tp.Paint(nil)
				if on {
					p.AnimationFrameRate(60)
				}
			})
			Box().Style(style.Width(10), style.Height(10)).Draw(func(*Painter, Rect) { other++ })
		})
	}, 200, 100)
	tt.Frame()
	was, still := painted, other
	for range 10 {
		tt.Advance(time.Second / 60)
	}
	if painted-was < 9 || other != still {
		t.Errorf("painted %d times in ten frames, what is beside it %d", painted-was, other-still)
	}
	on = false
	tt.Advance(time.Second / 60)
	was = painted
	tt.Advance(time.Second)
	if painted != was {
		t.Error("goes on after it is done")
	}
}
