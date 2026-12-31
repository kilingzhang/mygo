package editor

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lateBox is as high as h, which it tells only once it was placed.
type lateBox struct{ h, now float32 }

func (l *lateBox) ContentSize() (float32, float32) { return 0, l.now }
func (l *lateBox) Place(_, _ float32)              { l.now = l.h }

// A block whose Content takes another height once it is placed, or later, moves
// the lines under it, and keeps its presses over all of it.
func TestBlocksGrow(t *testing.T) {
	for _, fit := range []bool{false, true} {
		var high *ui.Signal[float32]
		var late, below ui.Element
		clicks := 0
		st := &State{Buffer: NewBuffer("one\ntwo\n" + strings.Repeat("more\n", 5)), FitContent: fit}
		tt := newTester(func() {
			high = ui.NewSignal[float32](20)
			ui.Column().Style(fillStyle).Children(func() {
				View(st).Style(style.When(func() bool { return !fit }, style.Grow(1)))
			})
			st.SetBlocks([]Block{
				{Line: 0, Interactive: true, Content: func(e ui.Element, _ Block) {
					e.Children(func() {
						late = ui.Box().Style(style.Width(style.Fill)).OnClick(func() { clicks++ }).Placer(&lateBox{h: 50})
					})
				}},
				{Line: 1, Content: func(e ui.Element, _ Block) {
					e.Children(func() { below = ui.Box().Style(style.Dynamic(func() style.Attr { return style.Height(high.Get()) })) })
				}},
			})
		}, 300, 600)
		tt.Tester.Frame() // not tt.Frame, which refreshes the State
		if h := late.Bounds().H; h != 50 {
			t.Fatalf("fit %v: a block that says its height late is %v high", fit, h)
		}
		if gap := st.LineTop(1) - st.LineTop(0); gap < 50 {
			t.Fatalf("fit %v: the line under it is %v below", fit, gap)
		}
		r := late.Bounds()
		tt.ClickAt(r.X+20, r.Y+45)
		if clicks != 1 {
			t.Fatalf("fit %v: a press at its foot does not reach it", fit)
		}
		before := st.LineTop(2)
		high.Set(70)
		tt.Tester.Frame() // not tt.Frame, which refreshes the State
		if h := below.Bounds().H; h != 70 {
			t.Fatalf("fit %v: the block that grew is %v high", fit, h)
		}
		if moved := st.LineTop(2) - before; moved != 50 {
			t.Fatalf("fit %v: the lines under it moved by %v", fit, moved)
		}
	}
}
