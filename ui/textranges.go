package ui

import (
	"math"
	"slices"
	"sort"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// TextRange styles runes Start up to End of a text input's text, as a
// message field shows the mentions in what is typed (TextRanges).
type TextRange struct {
	Start, End int
	Color      style.Color
	Weight     style.Weight
	// Font and Size, where they are set, and Italic draw the range in
	// another font than the input's: a heading larger, code in a
	// monospaced one.
	Font   string
	Size   float32
	Italic bool
	// Hidden draws nothing of the range, which takes no room either: the
	// marks around a word an editor of Markdown shows bold. The caret
	// still steps over its runes.
	Hidden bool
	// ObjectWidth, when positive, leaves the range that much room in DIPs in
	// all, in place of its runes, ObjectHeight above the baseline and
	// ObjectDescent below it: for a chip the app draws there (RangeRects).
	ObjectWidth, ObjectHeight, ObjectDescent float32
	// Hang starts the rows after the first of each line of the text whose
	// first rune is in the range that far in, in DIPs, as an item of a list
	// hangs beside its number.
	Hang float32
	// Background fills the range and Radius rounds its corners.
	Background style.Color
	Radius     float32
	// BorderWidth strokes the inside edge in DIPs with BorderColor.
	BorderWidth float32
	BorderColor style.Color
	// PaddingX adds room in DIPs before the range's first rune and after
	// its last, inside its box, as CSS's inline boxes with
	// box-decoration-break: slice: where a line breaks inside the range,
	// its box goes on to the next line with no padding or border there.
	PaddingX float32

	// box is the given range, counted from 1, whose box a run of
	// sortRanges draws: runs of one range's box draw one box. joined is
	// set where it carries the box of the run before it on.
	box    int
	joined bool
	// room is the part of ObjectWidth that each of its runes takes.
	room float32
}

// hiddenSize is the size of the runes of a range that takes no room.
const hiddenSize = 1e-4

// shapes reports whether the range takes other room than plain text.
func (r *TextRange) shapes() bool {
	return r.Weight > 0 || r.PaddingX > 0 || r.Font != "" || r.Size > 0 || r.Italic || r.Hidden || r.room > 0
}

// span is how the layout takes the range, up to rune end.
func (r *TextRange) span(end int) text.Span {
	sp := text.Span{End: end, Family: r.Font, Size: max(r.Size, 0), Weight: int(r.Weight), Italic: r.Italic, PaddingX: max(r.PaddingX, 0)}
	if r.Hidden {
		sp.Size = hiddenSize
	}
	if r.room > 0 {
		sp.ObjectWidth, sp.ObjectHeight, sp.ObjectDescent = r.room, r.ObjectHeight, r.ObjectDescent
	}
	return sp
}

func (r TextRange) hasBox() bool {
	return r.Background.A > 0 || r.PaddingX > 0 || r.BorderWidth > 0 && r.BorderColor.A > 0
}

// TextRanges styles runs of the input's text: their colors, fonts and
// boxes. Ranges may overlap and nest, as the attributes of an attributed
// string do: where they do, each of Color, Weight, Font, Size, Italic,
// Hidden and the room of an object is that of the last
// range given that sets it. The box (background, border, radius and
// padding) comes from the last range with a fill, border or padding, and
// each range draws its box as one, whatever colors and weights other
// ranges give its runes, as a CSS inline box with box-decoration-break:
// slice; ranges side by side draw a box each. A password shows none. An
// input method's composition shows in the font of the range it is in, or
// goes on from, and in its box when it is inside the box's range.
//
// The ranges count runes of the text as it is: given a function, signal
// or memo, they follow it, as a message field finds its mentions in what
// is typed. Calls add up, the ranges of each given after those of the
// calls before it:
//
//	ui.TextInput(draft).TextRanges(func() []ui.TextRange {
//		var out []ui.TextRange
//		for _, m := range mentions(draft.Get()) {
//			out = append(out, ui.TextRange{Start: m.Start, End: m.End,
//				Color: s.Palette.Accent, Background: s.Palette.Selection, Radius: 4, PaddingX: 2})
//		}
//		return out
//	})
func (t *TextInputElement) TextRanges[V ListValue[TextRange]](v V) *TextInputElement {
	t.ed.bindRanges(v)
	return t
}

// TextRanges styles runs of the text area's text, as
// TextInputElement.TextRanges does; a range may go on over newlines.
func (t *TextAreaElement) TextRanges[V ListValue[TextRange]](v V) *TextAreaElement {
	t.ed.bindRanges(v)
	return t
}

// textRanges are the TextRanges of an editor: as given, and merged into
// runs apart (sortRanges).
type textRanges struct {
	// calls are the ranges of each call of TextRanges, in order.
	calls  [][]TextRange
	ranges []TextRange
	// apart says ranges are the runs sortRanges made of them.
	apart bool
	// hangs are the ranges with a Hang, sorted by their start.
	hangs []TextRange
	merge rangeMerge
	// paint is what the paragraph painting has of them, reused.
	paint rangePaint
}

// bindRanges styles runs of the text with the ranges v gives, after
// those of the calls before.
func (ed *textEdit) bindRanges[V ListValue[TextRange]](v V) {
	if !ed.alive() {
		return
	}
	if ed.tr == nil {
		ed.tr = &textRanges{}
		// Apps that never style ranges link none of it.
		ed.rangeStyle = (*textEdit).styleInReach
	}
	tr := ed.tr
	call := len(tr.calls)
	tr.calls = append(tr.calls, nil)
	bindItems(ed.alive, v, func(list []TextRange) {
		tr.calls[call] = append(tr.calls[call][:0], list...)
		ed.setRanges()
	})
}

// setRanges makes the ranges of the calls the ranges, laying out anew the
// paragraphs whose weights or padding they change.
func (ed *textEdit) setRanges() {
	if !ed.alive() {
		return
	}
	tr := ed.tr
	tr.ranges, tr.hangs = tr.ranges[:0], tr.hangs[:0]
	for _, list := range tr.calls {
		for _, r := range list {
			if r.End > r.Start {
				r.box, r.joined = 0, false
				r.room = max(r.ObjectWidth, 0) / float32(r.End-r.Start)
				if r.Hang > 0 {
					tr.hangs = append(tr.hangs, r)
				}
				r.ObjectWidth, r.Hang = 0, 0
				tr.ranges = append(tr.ranges, r)
			}
		}
	}
	slices.SortStableFunc(tr.hangs, func(a, b TextRange) int { return a.Start - b.Start })
	tr.apart = false
	shaped := false
	for k := range ed.paras {
		pa := &ed.paras[k]
		if pa.l == nil || !pa.ok {
			continue
		}
		a, b := ed.edges(k)
		if key, _ := ed.styleInReach(a, b, false); key != pa.l.Params.Spans || -ed.hangOf(k) != pa.l.Params.Indent {
			pa.ok = false
			shaped = true
		}
	}
	bits := dirtyPaint
	if shaped {
		bits |= dirtyLayout
	}
	ed.e.mark(ed.id, bits)
}

// hang returns how far in the rows after the first of the line of the text
// that starts at rune start do.
func (tr *textRanges) hang(start int) float32 {
	i := sort.Search(len(tr.hangs), func(i int) bool { return tr.hangs[i].Start > start })
	if i == 0 || tr.hangs[i-1].End <= start {
		return 0
	}
	return tr.hangs[i-1].Hang
}

// hangOf returns the hang of paragraph k, at most half of the area's width, so
// that an item deep in a narrow area keeps room for its text.
func (ed *textEdit) hangOf(k int) float32 {
	at := ed.tr.hang(ed.start(k))
	if ed.width > 0 {
		at = min(at, ed.width/2)
	}
	return at
}

// RangeRects returns where runes start to end of the text show, in the
// area's box, a rectangle as high as its row for each row they take: for a
// chip an app draws over a range (TextRange.ObjectWidth). There are none for
// those the area scrolled out of its view. It reads the text as it is laid
// out by now, so a Draw beside the area has it as the area draws it;
// TrackLines tells when it may have changed.
func (t *TextAreaElement) RangeRects(start, end int) []Rect {
	ed := t.ed
	if !ed.alive() || ed.width < 0 {
		return nil
	}
	start, end = max(start, 0), min(end, ed.n())
	if start >= end {
		return nil
	}
	n := ed.e.n(ed.id)
	left, top, right, bottom := ed.e.style(ed.id).edges()
	in := Rect{left, top, max(n.w-left-right, 0), max(n.h-top-bottom, 0)}
	var out []Rect
	for k := ed.paraOf(start); k <= ed.paraOf(end); k++ {
		y := top + ed.paraTop(k) - ed.scrollY
		if y > in.Y+in.H {
			break
		}
		if y+ed.paraTop(k+1)-ed.paraTop(k) < in.Y {
			continue
		}
		a, b := ed.edges(k)
		from, to := ed.laidRune(k, max(start, a)), ed.laidRune(k, min(end, b))
		if from >= to {
			continue
		}
		for _, r := range ed.layoutOf(k).Selection(from, to) {
			at := Rect{left - ed.scrollX + r.X, y + r.Y, r.W, r.H}
			if in := at.Intersect(in); in.W > 0 && in.H > 0 {
				out = append(out, at)
			}
		}
	}
	return out
}

// LineRect returns where line i of the text shows in the area's box, with all
// of its rows, also where the area scrolled it out of its view. As RangeRects,
// it reads the text as it is laid out by now.
func (t *TextAreaElement) LineRect(i int) Rect {
	ed := t.ed
	if !ed.alive() || ed.width < 0 || i < 0 || i >= len(ed.paras) {
		return Rect{}
	}
	n := ed.e.n(ed.id)
	left, top, right, _ := ed.e.style(ed.id).edges()
	y := ed.paraTop(i)
	return Rect{left, top + y - ed.scrollY, max(n.w-left-right, 0), ed.paraTop(i+1) - y}
}

// DrawUnder has fn paint behind the text of the area and its selection, in the
// area's box, whenever the area paints: the panels behind lines of code, which
// go along with them as it scrolls (LineRect). The area does not cut off what
// fn paints beside it. DrawOver paints over the text.
func (t *TextAreaElement) DrawUnder(fn func(p *Painter, r Rect)) *TextAreaElement {
	if t.ed.alive() {
		t.ed.under = fn
		t.ed.e.mark(t.ed.id, dirtyPaint)
	}
	return t
}

// laidRune returns where rune i of the text is in the layout of paragraph k,
// after what an input method composes at the caret before it.
func (ed *textEdit) laidRune(k, i int) int {
	at := i - ed.start(k)
	if ed.composing != "" && k == ed.paraOf(ed.caret) && i > ed.caret {
		at += utf8.RuneCountInString(ed.composing)
	}
	return at
}

// rangeSpans returns the layout spans of the ranges in runes start up to
// end of the text, for its fonts, padding and objects, and, if paint, how to
// paint their colors and boxes: nil without ranges, or for a password.
func (ed *textEdit) rangeSpans(start, end int, paint bool) (string, *rangePaint) {
	if ed.rangeStyle == nil || ed.password || ed.code != nil {
		return "", nil
	}
	return ed.rangeStyle(ed, start, end, paint)
}

// rangeMerge is what sortRanges reuses from one merge to the next.
type rangeMerge struct {
	given          []TextRange
	points, starts []int
	all, boxes     rangeHeap
	parts          [len(rangeParts)]rangeHeap
}

// rangeParts are what a range may set of a run, each on its own.
var rangeParts = [...]struct {
	set  func(r *TextRange) bool
	take func(to, from *TextRange)
}{
	{func(r *TextRange) bool { return r.Color.A > 0 }, func(to, from *TextRange) { to.Color = from.Color }},
	{func(r *TextRange) bool { return r.Weight != 0 }, func(to, from *TextRange) { to.Weight = from.Weight }},
	{func(r *TextRange) bool { return r.Font != "" }, func(to, from *TextRange) { to.Font = from.Font }},
	{func(r *TextRange) bool { return r.Size > 0 }, func(to, from *TextRange) { to.Size = from.Size }},
	{func(r *TextRange) bool { return r.Italic }, func(to, _ *TextRange) { to.Italic = true }},
	{func(r *TextRange) bool { return r.Hidden }, func(to, _ *TextRange) { to.Hidden = true }},
	{func(r *TextRange) bool { return r.room > 0 }, func(to, from *TextRange) {
		to.room, to.ObjectHeight, to.ObjectDescent = from.room, from.ObjectHeight, from.ObjectDescent
	}},
}

// alike reports whether r and o style their runes the same.
func (r TextRange) alike(o TextRange) bool {
	o.Start, o.End, o.joined = r.Start, r.End, r.joined
	return r == o
}

// sortRanges splits the ranges into runs apart, sorted by start, where
// each of rangeParts and the box takes the last range setting it, as
// TextRanges says. It takes O(n log n) for n ranges: a sweep over their
// ends, with the ranges covering it on heaps by the order they were given
// in.
func (tr *textRanges) sortRanges() {
	m := &tr.merge
	given := append(m.given[:0], tr.ranges...)
	points, starts := m.points[:0], m.starts[:0]
	for i, r := range given {
		points = append(points, r.Start, r.End)
		starts = append(starts, i)
	}
	slices.Sort(points)
	points = slices.Compact(points)
	slices.SortFunc(starts, func(a, b int) int { return given[a].Start - given[b].Start })
	m.all, m.boxes = m.all[:0], m.boxes[:0]
	for i := range m.parts {
		m.parts[i] = m.parts[i][:0]
	}
	out, next := tr.ranges[:0], 0
	for k := 0; k+1 < len(points); k++ {
		from, to := points[k], points[k+1]
		for ; next < len(starts) && given[starts[next]].Start <= from; next++ {
			i := starts[next]
			m.all.push(i)
			for p := range rangeParts {
				if rangeParts[p].set(&given[i]) {
					m.parts[p].push(i)
				}
			}
			if given[i].hasBox() {
				m.boxes.push(i)
			}
		}
		if _, ok := m.all.top(given, from); !ok {
			continue // between ranges
		}
		r := TextRange{Start: from, End: to}
		for p := range rangeParts {
			if i, ok := m.parts[p].top(given, from); ok {
				rangeParts[p].take(&r, &given[i])
			}
		}
		if i, ok := m.boxes.top(given, from); ok {
			b := given[i]
			r.Background, r.Radius, r.PaddingX = b.Background, b.Radius, b.PaddingX
			r.BorderWidth, r.BorderColor = b.BorderWidth, b.BorderColor
			r.box = i + 1
		}
		if n := len(out); n > 0 && out[n-1].End == from && out[n-1].box == r.box {
			if prev := &out[n-1]; prev.alike(r) {
				prev.End = to // a run as one, as an attributed string's
				continue
			}
			r.joined = r.box != 0 // another run of the same box
		}
		out = append(out, r)
	}
	m.given, m.points, m.starts = given[:0], points[:0], starts[:0]
	tr.ranges, tr.apart = out, true
}

// rangeHeap is a heap of ranges by the order they were given in, the last
// on top.
type rangeHeap []int

func (h *rangeHeap) push(i int) {
	*h = append(*h, i)
	s := *h
	for j := len(s) - 1; j > 0; {
		p := (j - 1) / 2
		if s[p] >= s[j] {
			break
		}
		s[p], s[j] = s[j], s[p]
		j = p
	}
}

// top returns the last range given that covers at, taking off those that
// end by it, which cover nothing after it either.
func (h *rangeHeap) top(given []TextRange, at int) (int, bool) {
	s := *h
	for len(s) > 0 && given[s[0]].End <= at {
		n := len(s) - 1
		s[0] = s[n]
		s = s[:n]
		for j := 0; ; {
			c := 2*j + 1
			if c >= n {
				break
			}
			if c+1 < n && s[c+1] > s[c] {
				c++
			}
			if s[j] >= s[c] {
				break
			}
			s[j], s[c] = s[c], s[j]
			j = c
		}
	}
	*h = s
	if len(s) == 0 {
		return 0, false
	}
	return s[0], true
}

// inReach returns the runs from the first that can reach rune start.
func (tr *textRanges) inReach(start int) []TextRange {
	if !tr.apart {
		tr.sortRanges()
	}
	// The runs are sorted and apart: of those starting before start, only
	// the last can reach in. A paragraph of a long text skips the others
	// rather than walking them all.
	first := sort.Search(len(tr.ranges), func(i int) bool { return tr.ranges[i].Start >= start })
	if first > 0 && tr.ranges[first-1].End > start {
		first--
	}
	return tr.ranges[first:]
}

// rangePaint is how a paragraph paints its ranges: runs, the range of
// each layout span in styles (zero between ranges).
type rangePaint struct {
	runs   []TextRange
	styles []text.Span
	// paints says a run has a color or a box.
	paints bool
}

// styleInReach styles runes start up to end of the text with the runs of
// the ranges in reach of start, as styleRanges.
func (ed *textEdit) styleInReach(start, end int, paint bool) (string, *rangePaint) {
	return ed.styleRanges(ed.tr.inReach(start), start, end, paint)
}

// styleRanges builds the layout spans of ranges, runs sorted and apart, in
// runes start up to end of the text and, if paint, how to paint them. Only
// what takes other room needs layout spans. An input method's composition at
// the caret, between start and end, sits between the runs, in the font of
// the one it goes on from, and those after it move past it.
func (ed *textEdit) styleRanges(ranges []TextRange, start, end int, paint bool) (string, *rangePaint) {
	tr := ed.tr
	reach := len(ranges)
	if !paint {
		shapes := false
		for i, r := range ranges {
			if r.Start >= end {
				reach = i
				break
			}
			shapes = shapes || r.shapes() && max(r.Start, start) < min(r.End, end)
		}
		if !shapes {
			return "", nil
		}
	}
	caret, n := -1, 0
	if ed.composing != "" && start <= ed.caret && ed.caret <= end {
		caret, n = ed.caret, utf8.RuneCountInString(ed.composing)
	}
	// local is where rune i is in the layout: a run that starts at the
	// caret starts after the composition, one that ends there ends before it.
	local := func(i int, starts bool) int {
		if caret >= 0 && (i > caret || i == caret && starts) {
			i += n
		}
		return i - start
	}
	var styles []text.Span
	var runs []TextRange
	if paint {
		styles, runs = tr.paint.styles[:0], tr.paint.runs[:0]
	} else {
		styles = make([]text.Span, 0, 2*reach+1)
	}
	at := 0
	// add adds the run of r from from to to, which carries r's box on past
	// its start or end when openStart or openEnd: one box, padded only at
	// its ends (text.Span.Slice).
	add := func(from, to int, r TextRange, openStart, openEnd bool) {
		if from > at {
			styles = append(styles, text.Span{End: from})
			if paint {
				runs = append(runs, TextRange{})
			}
		}
		st := r.span(to)
		if r.box != 0 {
			st.Slice, st.OpenStart, st.OpenEnd = true, openStart, openEnd
		}
		styles = append(styles, st)
		if paint {
			runs = append(runs, r)
		}
		at = to
	}
	shapes, paints := false, false
	for k, r := range ranges[:reach] {
		if r.Start >= end {
			break
		}
		from, to := max(r.Start, start), min(r.End, end)
		if from >= to {
			continue
		}
		// The box goes on before start or after end, on the lines of the
		// paragraphs around, and into the runs of the box beside.
		openStart := from > r.Start || r.joined
		openEnd := to < r.End || k+1 < len(ranges) && ranges[k+1].joined && ranges[k+1].Start == r.End
		if from < caret && caret < to {
			add(local(from, true), local(caret, false), r, openStart, true)
			if r.box != 0 || r.composes() {
				// A composition inside a box is in it.
				in := r.composed()
				in.Background, in.Radius, in.PaddingX = r.Background, r.Radius, r.PaddingX
				in.BorderWidth, in.BorderColor, in.box = r.BorderWidth, r.BorderColor, r.box
				add(local(caret, false), local(caret, true), in, true, true)
			}
			add(local(caret, true), local(to, false), r, true, openEnd)
		} else {
			add(local(from, true), local(to, false), r, openStart, openEnd)
			if to == caret && r.composes() {
				add(at, at+n, r.composed(), false, false)
			}
		}
		shapes = shapes || r.shapes()
		paints = paints || r.Color.A > 0 || r.Hidden || r.hasBox()
	}
	key := ""
	if shapes {
		key = text.EncodeSpans(styles)
	}
	if !paint {
		return key, nil
	}
	tr.paint = rangePaint{runs: runs, styles: styles, paints: paints}
	if !paints {
		return key, nil
	}
	return key, &tr.paint
}

// composes reports whether what an input method composes in the range, or
// right after it, shows in its font, as what is typed there will.
func (r *TextRange) composes() bool {
	return (r.Weight > 0 || r.Font != "" || r.Size > 0 || r.Italic) && !r.Hidden && r.room == 0
}

// composed is how that shows.
func (r *TextRange) composed() TextRange {
	return TextRange{Weight: r.Weight, Font: r.Font, Size: r.Size, Italic: r.Italic}
}

// at returns the run holding rune r of the layout, -1 for none.
func (rp *rangePaint) at(r int) int {
	k := sort.Search(len(rp.styles), func(i int) bool { return rp.styles[i].End > r })
	if k == len(rp.styles) {
		return -1
	}
	return k
}

// color returns the color of the glyph of rune r, if its run has one.
func (rp *rangePaint) color(r int) (style.Color, bool) {
	if k := rp.at(r); k >= 0 && rp.runs[k].Hidden {
		return style.Color{}, true
	} else if k >= 0 && rp.runs[k].Color.A > 0 {
		return rp.runs[k].Color, true
	}
	return style.Color{}, false
}

// glyphRuns calls fn with each run of the glyphs of a line in one run of
// the ranges: the run's index (-1 past them), its glyphs [i, j), and its
// left and right, from the left of the text.
func (rp *rangePaint) glyphRuns(line *text.Line, fn func(k, i, j int, x0, x1 float32)) {
	gs := line.Glyphs
	for i := 0; i < len(gs); {
		k := rp.at(gs[i].Cluster)
		x0, x1 := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		j := i
		for ; j < len(gs) && rp.at(gs[j].Cluster) == k; j++ {
			x0, x1 = min(x0, gs[j].X), max(x1, gs[j].X+gs[j].Advance)
		}
		fn(k, i, j, x0, x1)
		i = j
	}
}

// boxes paints the boxes of the runs of l, laid out from (x, y): a box a
// range, padded as one (text.Span.Slice), which the runs it carries on
// into go on with, on each line it takes.
func (rp *rangePaint) boxes(p *Painter, l *text.Layout, x, y float32) {
	for li := range l.Lines {
		line := &l.Lines[li]
		if y+line.Y > p.clip.Y+p.clip.H || y+line.Y+line.Height < p.clip.Y {
			continue
		}
		box := struct {
			k, last, i, j int
			x0, x1        float32
		}{k: -1}
		flush := func() {
			if box.k >= 0 {
				rp.box(p, line, x, y, box.k, box.i, box.j, box.x0, box.x1)
				box.k = -1
			}
		}
		rp.glyphRuns(line, func(k, i, j int, x0, x1 float32) {
			if k < 0 || !rp.styles[k].Slice {
				flush()
				return
			}
			if lo, hi := min(box.last, k), max(box.last, k); box.k >= 0 && hi == lo+1 && rp.styles[lo].OpenEnd && rp.styles[hi].OpenStart {
				box.last, box.j, box.x0, box.x1 = k, j, min(box.x0, x0), max(box.x1, x1)
				return
			}
			flush()
			box.k, box.last, box.i, box.j, box.x0, box.x1 = k, k, i, j, x0, x1
		})
		flush()
	}
}

// box fills and strokes the box of run k on a line, over the glyphs
// [i, j) from x0 to x1: its corners round and its border shows only at
// the box's ends, not where it goes on, on another line, as
// box-decoration-break: slice draws it.
func (rp *rangePaint) box(p *Painter, line *text.Line, x, y float32, k, i, j int, x0, x1 float32) {
	s := &rp.runs[k]
	border := s.BorderWidth
	if s.BorderColor.A == 0 {
		border = 0
	}
	if s.Background.A == 0 && border <= 0 {
		return
	}
	pl, left := line.BoxEdge(rp.styles, i, true)
	pr, right := line.BoxEdge(rp.styles, j-1, false)
	r := Rect{x + x0 - pl, y + line.Y, x1 - x0 + pl + pr, line.Height}
	if s.Radius > 0 || s.PaddingX > 0 {
		size := line.Glyphs[i].Size
		if s.PaddingX <= 0 {
			// No room left: a little wider than the glyphs, at its ends.
			pl, pr = 0, 0
			if px := min(size*0.22, s.Radius); left {
				pl = px
			}
			if px := min(size*0.22, s.Radius); right {
				pr = px
			}
		}
		r = Rect{x + x0 - pl, y + line.Baseline - size*0.98, x1 - x0 + pl + pr, size * 1.32}
	}
	radius := max(s.Radius, 0) * p.scale
	radii := [4]float32{radius, radius, radius, radius} // from the top left, clockwise
	sides := [4]float32{border, border, border, border} // top, right, bottom, left
	if !left {
		radii[0], radii[3], sides[3] = 0, 0, 0
	}
	if !right {
		radii[1], radii[2], sides[1] = 0, 0, 0
	}
	bg, bc := p.e.theme.Resolve(s.Background), p.e.theme.Resolve(s.BorderColor)
	op := scene.Op{Kind: scene.OpFill, Rect: p.snap(r), Radii: radii, Continuous: continuousCorners, Color: sceneColor(bg)}
	if w := p.borders(sides); scene.HasBorder(w) {
		op.Border, op.BorderColor = w, sceneColor(bc)
	} else {
		bc = style.Color{}
	}
	op.Wide = p.wide(bg, style.Color{}, bc)
	p.add(op)
}
