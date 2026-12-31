package markdown

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// TextView is a text of a view, as Options.Text is given it: that of a
// paragraph, a heading or a cell of a table, or lines of a code block.
type TextView struct {
	ui.Element
	// Kind is the kind of its block: parser.Paragraph, parser.Heading,
	// parser.TableCell or parser.CodeBlock.
	Kind parser.Kind
	// DrawObject, when the function given the view sets it, paints each
	// object in the text, math or the icon of a link, which draw paints as
	// without it: src is where in the view's source it comes from.
	DrawObject func(p *ui.Painter, src int, draw func())

	st *viewState
	r  *blockRow
	ch *codeChunk
}

// textMade gives el, the text of r or of the lines ch of its code, to
// Options.Text.
func (st *viewState) textMade(el ui.Element, r *blockRow, ch *codeChunk) {
	if st.o.Text == nil {
		return
	}
	t := &TextView{Element: el, Kind: st.doc.Block(r.i).Kind, st: st, r: r, ch: ch}
	if ch == nil {
		r.view = t
	}
	st.o.Text(t)
}

// Range returns where in the view's source the block of the text is.
func (t *TextView) Range() (start, end int) {
	b := t.st.doc.Block(t.r.i)
	return b.Start, b.End
}

// Sources appends to dst where in the view's source each rune of the text
// comes from, in bytes, as the text is now: an object where its math or its
// link starts.
func (t *TextView) Sources(dst []int) []int {
	d := t.st.doc
	if t.ch != nil {
		first := 0
		for k, ch := range t.r.code.chunks {
			if ch == t.ch {
				first = k * chunkLines
			}
		}
		last := min(first+chunkLines, d.LineCount(t.r.i))
		from, leads := len(dst), t.ch.leads
		lead := func(at int) {
			for len(leads) > 0 && leads[0] == len(dst)-from {
				leads = leads[1:]
				for range leadRunes {
					dst = append(dst, at)
				}
			}
		}
		for k := first; k < last; k++ {
			line, at := d.Line(t.r.i, k)
			if k > first {
				dst = append(dst, max(at-1, 0)) // the newline before
			}
			start, end := d.LineSource(t.r.i, k)
			pad := len(line) - (end - start) // spaces that stand for a tab
			for i := range line {
				lead(at + max(i-pad, 0))
				dst = append(dst, at+max(i-pad, 0))
			}
		}
		return dst
	}
	p := &t.r.para
	for k := range p.marks {
		m := &p.marks[k]
		for i := range p.spans[k].Text {
			at := m.src
			if m.exact {
				at += i
			}
			dst = append(dst, at)
		}
	}
	return dst
}

// object paints an object of the text from src through DrawObject.
func (r *blockRow) object(p *ui.Painter, src int, draw func()) {
	if r.view != nil && r.view.DrawObject != nil {
		r.view.DrawObject(p, src, draw)
		return
	}
	draw()
}
