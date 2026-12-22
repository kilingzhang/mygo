package markdown

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// tableState keeps a table's column widths, which only grow while the
// table is being written, so that its columns do not jump as its cells
// fill.
type tableState struct {
	widths, natural []float32
	seen            bool
}

// narrowTable is the view width under which a filling table shares the
// whole width between its columns, without Theme.TableMaxColumn.
const narrowTable = 520

// shareColumns divides target between columns whose text takes natural
// widths on one line. Each column gets at least minCol, or its natural
// width if that is less, and the rest goes to the columns in proportion to
// what their text still wants, so that the wordier column of a narrow view
// is the wider one. It reports false when even the least widths do not fit,
// which leaves the table to scroll sideways.
func shareColumns(natural []float32, target, minCol float32) ([]float32, bool) {
	out := make([]float32, len(natural))
	var least, total, wanted float32
	for k, w := range natural {
		out[k] = min(w, minCol)
		least += out[k]
		total += w
		// No column asks for more than the whole view, so that one long
		// cell does not squeeze the others to their least.
		wanted += min(w, target) - out[k]
	}
	if len(natural) == 0 || total <= 0 || least > target {
		return nil, false
	}
	for k, w := range natural {
		if total <= target {
			out[k] = w * target / total
		} else if wanted > 0 {
			out[k] += (target - least) * (min(w, target) - out[k]) / wanted
		}
	}
	return out, true
}

// fitColumns narrows the widest of columns of widths until they add up to
// target, and no others: a column narrower than the cap they are narrowed to
// keeps the width its text needs, as one that is shrunk with the rest wraps
// its text ("pass" under "✅") for a few DIPs it never needed to give up.
// The widest columns end up as wide as one another, none under minCol. It
// reports false when the columns do not fit even so, which leaves the
// table to scroll sideways.
func fitColumns(widths []float32, target, minCol float32) ([]float32, bool) {
	var least, total float32
	for _, w := range widths {
		least += min(w, minCol)
		total += w
	}
	if least > target+2 {
		return nil, false
	}
	if total <= target {
		return slices.Clone(widths), true
	}
	// Columns keep their widths from the narrowest up while the cap they
	// leave is no narrower than they are; the cap is what the rest share.
	order := slices.Clone(widths)
	slices.Sort(order)
	left, limit := target, order[len(order)-1]
	for i, w := range order {
		share := left / float32(len(order)-i)
		if w > share {
			limit = share
			break
		}
		left -= w
	}
	limit = max(limit, minCol)
	out := make([]float32, len(widths))
	for k, w := range widths {
		out[k] = min(w, limit)
	}
	return out, true
}

// readable reports whether fitted narrows no column of widths below least,
// under which a wrapped cell reads worse than a table that scrolls.
func readable(widths, fitted []float32, least float32) bool {
	for k, w := range fitted {
		if w < widths[k]-0.5 && w < least {
			return false
		}
	}
	return true
}

// table builds a table: rows of cells as wide as their column's widest,
// up to Theme.TableMaxColumn, which wrap beyond, scrolling sideways when
// wider than the view.
func (st *viewState) table(c *ui.Context, i int, base spanStyle) ui.Element {
	d := st.doc
	th := &st.th
	b := d.Block(i)
	if st.tables == nil {
		st.tables = map[int]*tableState{}
	}
	ts := st.tables[b.Start]
	if ts == nil {
		ts = &tableState{}
		st.tables[b.Start] = ts
	}
	ts.seen = true
	cols := len(b.Align)
	padX, padY := th.em(th.TableCellPadding[0]), th.em(th.TableCellPadding[1])
	maxW := th.em(th.TableMaxColumn)
	// The widths of the columns, from their cells' text.
	widths := make([]float32, cols)
	// The same without the cap, for a narrow view.
	natural := make([]float32, cols)
	if b.Open {
		copy(widths, ts.widths)
		copy(natural, ts.natural)
	}
	for r := i + 1; r < d.Block(i).Next; r = d.Block(r).Next {
		row := d.Block(r)
		k := 0
		for cell := r + 1; cell < d.Block(r).Next; cell = d.Block(cell).Next {
			if k >= cols {
				break
			}
			s := base
			if row.Header {
				s.weight = th.StrongWeight
			}
			p := st.para(cell, s)
			if !p.measured {
				p.width, p.measured = 0, true
				for _, pc := range p.pieces {
					pw, _ := c.MeasureText(0, pc.spans...)
					p.width += pw
				}
			}
			widths[k] = max(widths[k], min(p.width, maxW)+2*padX+1)
			natural[k] = max(natural[k], p.width+2*padX+1)
			k++
		}
	}
	ts.widths = append(ts.widths[:0], widths...)
	ts.natural = append(ts.natural[:0], natural...)
	// A top-level table wider than its column spreads evenly into the room
	// beside it, as far as it needs and Theme.TableBleed allows. It does so
	// inside a box as wide as the column, which measures that width and
	// takes the space the view puts above the block.
	var box, scroll ui.Element
	var availW float32
	if b.Parent == 0 {
		box = ui.Column(c).AlignSelf(ui.Stretch)
		availW = box.LayoutBounds().W
		box.Children(func() { scroll = ui.ScrollHorizontal(c).AlignSelf(ui.Stretch) })
	} else {
		scroll = ui.ScrollHorizontal(c).AlignSelf(ui.Stretch)
		box = scroll
		availW = scroll.LayoutBounds().W
	}
	if th.TableBleed > 0 || th.TableFillWidth {
		// The columns share the width the last frame gave the table: where
		// this one gives another, as a table just appearing, build it again.
		used := availW
		box.Draw(func(_ *ui.Painter, r ui.Rect) {
			if math.Abs(float64(r.W-used)) > 0.5 {
				c.Invalidate()
			}
		})
	}
	if th.TableBleed > 0 && b.Parent == 0 && availW > 0 {
		var totalW, wanted float32
		for _, w := range widths {
			totalW += w
		}
		// With room beside the column, a column that wraps takes some of it,
		// up to twice the cap, so that rows stay short.
		for k := range widths {
			wanted += max(0, min(natural[k], 2*maxW+2*padX+1)-widths[k])
		}
		if spare := availW - 2 + 2*th.TableBleed - totalW; spare > 0 && wanted > 0 {
			share := min(1, spare/wanted)
			for k := range widths {
				grow := share * max(0, min(natural[k], 2*maxW+2*padX+1)-widths[k])
				widths[k] += grow
				totalW += grow
			}
		}
		if over := totalW - (availW - 2); over > 1 {
			bleed := min(th.TableBleed, float32(math.Ceil(float64(over/2))))
			scroll.Margin(0, -bleed)
			availW += 2 * bleed
		}
	}
	if th.TableFillWidth && cols > 0 {
		if availW > 0 && availW < narrowTable {
			if shared, ok := shareColumns(natural, availW-2, th.em(6)+2*padX); ok {
				widths = shared
			}
		} else if availW >= narrowTable {
			targetW := availW - 2
			var totalW float32
			for _, w := range widths {
				totalW += w
			}
			if totalW > 0 && totalW < targetW-1 {
				extra := targetW - totalW
				for k := range widths {
					widths[k] += extra * (widths[k] / totalW)
				}
			} else if cols >= 2 && totalW > targetW+1 && totalW <= targetW*1.35 {
				minCol := max(float32(96), 2*padX+48)
				if fitted, ok := fitColumns(widths, targetW, minCol); ok && readable(widths, fitted, th.em(12)+2*padX) {
					widths = fitted
				}
			}
		}
	}
	rad := th.TableRadius
	if rad <= 0 {
		rad = th.em(0.3)
	}
	scroll.Children(func() {
		grid := ui.Column(c).Border(1, th.TableBorder).Radius(rad).Clip().Shrink(0).Role(ui.RoleTable)
		grid.Children(func() {
			n := 0
			for r := i + 1; r < d.Block(i).Next; r = d.Block(r).Next {
				row := d.Block(r)
				rowEl := ui.Row(c).Role(ui.RoleRow).AlignItems(ui.Stretch)
				if row.Header {
					rowEl.Background(th.TableHeader)
				} else if n%2 == 1 && th.TableStripe.A > 0 {
					rowEl.Background(th.TableStripe)
				}
				if n > 0 {
					rowEl.BorderWidth(1, 0, 0, 0).BorderColor(th.TableBorder)
				}
				if st.fade != nil && b.Open {
					if a := st.fade(row.Start); a < 1 {
						rowEl.Opacity(a)
					}
				}
				header := row.Header
				rowEl.Children(func() {
					k := 0
					for cell := r + 1; cell < d.Block(r).Next; cell = d.Block(cell).Next {
						if k >= cols {
							break
						}
						s := base
						role := ui.RoleCell
						if header {
							s.weight = th.StrongWeight
							role = ui.RoleColumnHeader
						}
						box := ui.Column(c).Width(widths[k]).Padding(padY, padX).Role(role)
						if k > 0 {
							box.BorderWidth(0, 0, 0, 1).BorderColor(th.TableBorder)
						}
						align := ui.Start
						switch b.Align[k] {
						case parser.AlignCenter:
							align = ui.Center
						case parser.AlignRight:
							align = ui.End
						}
						box.Children(func() { st.paragraph(c, cell, s).TextAlign(align) })
						k++
					}
				})
				n++
			}
		})
	})
	return box
}
