package ui

import (
	"slices"

	"github.com/egoist/mygo/style"
)

// TextPainting is a text painting itself through DrawText: laid out, and
// where it is.
type TextPainting struct {
	// Layout is the text, laid out, with its corner at X and Y of the
	// window. An element inside a RichText is one rune of it, U+FFFC, and
	// paints itself.
	Layout *TextLayout
	X, Y   float32

	p     *Painter
	tn    *textNode
	ts    *textStyle
	look  func(rune int, g *GlyphLook)
	looks []GlyphLook // of each rune, once it is asked for
	was   []int16     // the alpha of its color before that, -1 until it is
	dy    float32
	blurs bool
}

// GlyphLook is how a letter of a text shows (TextPainting.Paint).
type GlyphLook struct {
	// Color is the color of the letter, resolved: the text's or its run's
	// until it is set to another. The run's background and lines fade with
	// their first letter, as its alpha does.
	Color style.Color
	// Shadow, when set, is the color of a shadow under the letter, blurred by
	// Blur DIPs: of a letter without a color, it shows alone, out of focus.
	Shadow style.Color
	Blur   float32
	// DY moves the letter down by so many DIPs, where it would be otherwise.
	DY float32
}

// DrawText has fn paint the text of a Text, a Spans or a RichText in place of
// the text itself, for letters that come in one by one, move or change: the
// layout stays, and with it the lines, the links and the selection. fn calls
// t.Paint, which paints the text, each letter in the look a function gives it,
// and may paint more over it or under it. It runs as the element paints:
// p.AnimationFrameRate asks for the next frame, which paints this text alone.
//
//	ui.Text(title).DrawText(func(p *ui.Painter, t *ui.TextPainting) {
//		shown := int(p.Now().Sub(start) / (30 * time.Millisecond))
//		t.Paint(func(rune int, g *ui.GlyphLook) {
//			if rune > shown {
//				g.Color = style.Transparent
//			}
//		})
//	})
func (el Element) DrawText(fn func(p *Painter, t *TextPainting)) Element {
	if id := el.node(); id != 0 && el.c.e.n(id).kind == kindText {
		el.c.e.textNode(id).draw = fn
		el.c.e.mark(id, dirtyPaint)
	}
	return el
}

// Paint paints the text as it paints without DrawText or, with look, each
// letter as look says: it is asked once for the first rune of each letter in
// sight, a ligature or an emoji being one.
func (t *TextPainting) Paint(look func(rune int, g *GlyphLook)) {
	if look == nil {
		t.tn.paintAll(t.p, t.Layout, t.X, t.Y, t.ts)
		return
	}
	n := len(t.Layout.Runes)
	t.look, t.looks, t.was, t.blurs = look, make([]GlyphLook, n), make([]int16, n), false
	for i := range t.was {
		t.was[i] = -1
	}
	// The look of every letter in sight, and how far those moved are.
	moved := []float32{0}
	t.tn.painting = t
	defer func() { t.tn.painting = nil }()
	for li := range t.Layout.Lines {
		line := &t.Layout.Lines[li]
		// Letters may come from a little above or below their line.
		if t.Y+line.Y-line.Height > t.p.clip.Y+t.p.clip.H || t.Y+line.Y+2*line.Height < t.p.clip.Y {
			continue
		}
		for _, g := range line.Glyphs {
			if gl := t.at(g.Cluster); gl != nil && !slices.Contains(moved, gl.DY) {
				moved = append(moved, gl.DY)
			}
		}
	}
	if t.blurs {
		linkTextShadows()
	}
	for k, dy := range moved {
		t.dy = dy
		if k == 0 {
			t.tn.paintAll(t.p, t.Layout, t.X, t.Y, t.ts)
			continue
		}
		t.tn.paintGlyphs(t.p, t.Layout, t.X, t.Y+dy, t.ts, t.tn.colors(t.ts))
	}
}

// at returns the look of the letter a cluster starts, nil for none.
func (t *TextPainting) at(cluster int) *GlyphLook {
	if cluster < 0 || cluster >= len(t.looks) {
		return nil
	}
	g := &t.looks[cluster]
	if t.was[cluster] < 0 {
		t.was[cluster] = 0 // for spanStyle, which fades runs
		g.Color = t.ts.color
		if k := t.tn.spanAt(cluster); k >= 0 {
			t.tn.painting = nil
			g.Color = t.tn.runColor(k, t.ts)
			t.tn.painting = t
		}
		g.Color = t.p.e.theme.Resolve(g.Color)
		t.was[cluster] = int16(g.Color.A)
		t.look(cluster, g)
		t.blurs = t.blurs || g.Shadow.IsSet()
	}
	return g
}

// glyph returns the color and the shadow of the letter a cluster starts, as
// this pass, of those moved as far, paints it.
func (t *TextPainting) glyph(cluster int) (style.Color, textShadow) {
	g := t.at(cluster)
	if g == nil || g.DY != t.dy {
		return style.Transparent, textShadow{}
	}
	return g.Color, textShadow{blur: g.Blur, color: g.Shadow}
}

// fade returns how opaque the background and the lines of run k are, a on its
// own if ok: as much as its first letter.
func (t *TextPainting) fade(k int, a float32, ok bool) (float32, bool) {
	from := 0
	if k > 0 {
		from = t.tn.ends[k-1]
	}
	if from >= len(t.looks) || t.was[from] <= 0 || int16(t.looks[from].Color.A) == t.was[from] {
		return a, ok
	}
	if !ok {
		a = 1
	}
	return a * float32(t.looks[from].Color.A) / float32(t.was[from]), true
}

// Font returns the font of the letter at rune, for Shape: what stands in for
// a letter is of its size and weight.
func (t *TextPainting) Font(rune int) Font {
	ts := &t.ts.ts
	f := Font{Family: ts.Family, Size: ts.Size, Weight: ts.Weight, Italic: ts.Italic}
	if k := t.tn.spanAt(rune); k >= 0 {
		st := t.tn.spanStyle(k)
		if st.Font != "" {
			f.Family = st.Font
		}
		if st.FontSize > 0 {
			f.Size = st.FontSize
		}
		if st.FontWeight != 0 {
			f.Weight = int(st.FontWeight)
		}
		f.Italic = f.Italic || st.Italic
	}
	return f
}

// drawsText reports whether the element's text paints through DrawText.
func (x *nodeExt) drawsText() bool {
	tn, _ := x.widget.(*textNode)
	return tn != nil && tn.draw != nil
}
