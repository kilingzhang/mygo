package markdown

import (
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

// fits reports whether tables take their width from the view's.
func (th *Theme) fits() bool { return th.TableFillWidth || th.TableBleed != nil }

// tableColumns returns the widths of a table's columns in a view of width
// view, and how far the table spreads past each side of it. widths are what
// their text takes, up to Theme.TableMaxColumn, and natural without that cap;
// top tells a table that is in no other block.
func (th *Theme) tableColumns(widths, natural []float32, view float32, top bool) ([]float32, float32) {
	if view <= 0 || len(widths) == 0 || len(natural) != len(widths) {
		return widths, 0
	}
	widths = slices.Clone(widths)
	padX, maxW := th.em(th.TableCellPadding[0]), th.em(th.TableMaxColumn)
	var total, bleed float32
	for _, w := range widths {
		total += w
	}
	var room float32
	if th.TableBleed != nil && top {
		room = th.TableBleed()
	}
	if room > 0 {
		// With room beside the column, a column that wraps takes some of it,
		// up to twice the cap, so that rows stay short.
		var wanted float32
		more := func(k int) float32 { return max(0, min(natural[k], 2*maxW+2*padX+1)-widths[k]) }
		for k := range widths {
			wanted += more(k)
		}
		if spare := view - 2 + 2*room - total; spare > 0 && wanted > 0 {
			share := min(1, spare/wanted)
			for k := range widths {
				grow := share * more(k)
				widths[k] += grow
				total += grow
			}
		}
		if over := total - (view - 2); over > 1 {
			bleed = min(room, float32(math.Ceil(float64(over/2))))
			view += 2 * bleed
		}
	}
	if !th.TableFillWidth {
		return widths, bleed
	}
	target := view - 2
	switch {
	case view < narrowTable:
		if shared, ok := shareColumns(natural, target, th.em(6)+2*padX); ok {
			widths = shared
		}
	case total > 0 && total < target-1:
		extra := target - total
		for k := range widths {
			widths[k] += extra * (widths[k] / total)
		}
	case len(widths) >= 2 && total > target+1 && total <= target*1.35:
		if fitted, ok := fitColumns(widths, target, max(96, 2*padX+48)); ok && readable(widths, fitted, th.em(12)+2*padX) {
			widths = fitted
		}
	}
	return widths, bleed
}

// tableFit places a table as wide as its view gives it, or wider by what
// it spreads into the room beside it, telling its columns the width before
// they lay out.
type tableFit struct {
	box, table ui.Element
	view       *ui.Signal[float32]
	bleed      func() float32
	w, h       float32
}

func (f *tableFit) ContentSize() (w, h float32) { return f.w, f.h }

func (f *tableFit) Place(w, _ float32) {
	f.view.Set(w)
	out := ui.Untrack(f.bleed)
	_, h := f.table.MeasureWithin(w+2*out, 1e9)
	f.table.Place(-out, 0, w+2*out, h)
	if h != f.h || w != f.w {
		f.w, f.h = w, h
		f.box.Relayout()
	}
}

// fitTable makes a table that takes its width from the view, whose rows
// table makes in columns of the widths it is given.
func (st *viewState) fitTable(r *blockRow, table func(columns ui.Reader[[]float32]) ui.Element) {
	th, ts := &st.th, r.tab
	top := st.doc.Block(r.i).Parent == 0
	f := &tableFit{view: ui.NewSignal[float32](0).OwnedWrite()}
	columns := ui.NewMemoFunc(func() []float32 {
		c, _ := th.tableColumns(ts.widths.Get(), ts.natural.Get(), f.view.Get(), top)
		return c
	}, slices.Equal)
	f.bleed = func() float32 {
		_, b := th.tableColumns(ts.widths.Get(), ts.natural.Get(), f.view.Get(), top)
		return b
	}
	f.box = ui.Box().Style(style.AlignSelf(style.Stretch)).Children(func() { f.table = table(columns) }).Placer(f)
	if th.TableBleed != nil && top {
		ui.Watch(f.bleed, func(now, before float32) {
			if now != before {
				f.box.Relayout()
			}
		})
	}
}
