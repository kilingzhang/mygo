package markdown

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tableBounds lays src out in a column of 600 DIPs centered in a view of
// 1000 and returns where its table is, as far as it shows.
func tableBounds(t *testing.T, src string, bleed float32) ui.Rect {
	t.Helper()
	tt := ui.NewTester(func() {
		th := DefaultTheme(ui.Current().Theme())
		th.TableFillWidth = true
		th.TableBleed = func() float32 { return bleed }
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(style.Width(600)).Children(func() {
				View(src, &Options{Theme: th})
			})
		})
	}, 1000, 600)
	for range 3 {
		tt.Frame()
	}
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleTable {
			return n.Bounds
		}
	}
	t.Fatal("no table")
	return ui.Rect{}
}

// TestTableTakesItsWidthAtOnce checks that a table that just appeared asks for
// the frame that lays it out at the width it has: until something else drew
// the window, it stayed at the width it assumed.
func TestTableTakesItsWidthAtOnce(t *testing.T) {
	src := ui.NewSignal("text")
	tt := ui.NewTester(func() {
		th := DefaultTheme(ui.Current().Theme())
		th.TableFillWidth = true
		ui.Column().Style(style.Width(600)).Children(func() { View(src, &Options{Theme: th}) })
	}, 1000, 600)
	src.Set("| a | b |\n|---|---|\n| 1 | 2 |\n")
	tt.Frame()
	first := slices.Clone(tt.Image().Pix)
	for range 3 {
		tt.Frame()
	}
	if !slices.Equal(first, tt.Image().Pix) {
		t.Error("the table changed its layout after it showed")
	}
}

func wideTable(cols int) string {
	cell := "| a cell with quite a few words in it "
	return strings.Repeat(cell, cols) + "|\n" + strings.Repeat("|---", cols) + "|\n" + strings.Repeat(cell, cols) + "|\n"
}

func TestTableBleed(t *testing.T) {
	// A table that fits stays in its column.
	if got := tableBounds(t, "| a | b |\n|---|---|\n| 1 | 2 |\n", 180); got.X < 199 || got.W > 601 {
		t.Errorf("a table that fits moved to %+v", got)
	}
	// A wide one spreads into both margins, as far as allowed.
	got := tableBounds(t, wideTable(6), 180)
	if got.X < 19 || got.X > 21 || got.W < 955 {
		t.Errorf("a wide table is at %+v, want it from 20 and past 980", got)
	}
	// The space the view puts above a block does not undo the spread.
	if got := tableBounds(t, "# Title\n\ntext\n\n"+wideTable(6), 180); got.X > 21 || got.W < 955 {
		t.Errorf("a wide table after other blocks is at %+v", got)
	}
	// Without the allowance it stays put.
	if got := tableBounds(t, wideTable(6), 0); got.X < 199 {
		t.Errorf("a table with no bleed moved to %+v", got)
	}
	// A table inside a list or a quote keeps its place.
	quoted := "> " + strings.ReplaceAll(strings.TrimRight(wideTable(6), "\n"), "\n", "\n> ")
	if got := tableBounds(t, quoted, 180); got.X < 199 {
		t.Errorf("a quoted table moved to %+v", got)
	}
}

// A column that would wrap at the cap widens into the empty margins instead.
func TestTableBleedWidensWrappingColumns(t *testing.T) {
	long := strings.Repeat("abcd ", 40)
	src := "| key | note |\n|---|---|\n| " + long + " | " + long + " |\n"
	narrow, wide := tableBounds(t, src, 0), tableBounds(t, src, 180)
	if wide.H >= narrow.H {
		t.Errorf("with room beside it the table is %.0f high, without %.0f", wide.H, narrow.H)
	}
}

// The room beside a table may change while the view keeps its width, as in a
// column of text in the middle of a pane that is resized.
func TestTableFollowsTheRoomBesideIt(t *testing.T) {
	room := ui.NewSignal[float32](0)
	tt := ui.NewTester(func() {
		th := DefaultTheme(ui.Current().Theme())
		th.TableBleed = room.Get
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(style.Width(600)).Children(func() { View(wideTable(6), &Options{Theme: th}) })
		})
	}, 1000, 600)
	at := func() ui.Rect {
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleTable {
				return n.Bounds
			}
		}
		t.Fatal("no table")
		return ui.Rect{}
	}
	if got := at(); got.X < 199 {
		t.Fatalf("without room the table is at %+v", got)
	}
	room.Set(120)
	if got := at(); got.X < 79 || got.X > 81 {
		t.Errorf("with 120 beside it the table is at %+v, want it from 80", got)
	}
}
