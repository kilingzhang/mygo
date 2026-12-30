package markdown

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func sum(ws []float32) (t float32) {
	for _, w := range ws {
		t += w
	}
	return t
}

// A table a few DIPs too wide narrows its widest columns and leaves the
// narrow ones at the width their text needs, so that "✅ pass" does not wrap
// for want of 3 DIPs.
func TestFitColumnsSparesNarrowColumns(t *testing.T) {
	widths := []float32{235, 70, 67, 328}
	got, ok := fitColumns(widths, 698, 96)
	if !ok {
		t.Fatal("columns that can shrink did not fit")
	}
	if got[1] != 70 || got[2] != 67 || got[0] != 235 {
		t.Errorf("narrow columns changed: %v", got)
	}
	if math.Abs(float64(sum(got)-698)) > 0.01 {
		t.Errorf("fitted columns add up to %v, want 698", sum(got))
	}
	if got[3] >= 328 {
		t.Errorf("the widest column did not give way: %v", got)
	}
}

// Several wide columns end up as wide as one another, whatever order they
// come in.
func TestFitColumnsShrinksTheWidestToOneWidth(t *testing.T) {
	got, ok := fitColumns([]float32{400, 80, 300, 360}, 800, 96)
	if !ok {
		t.Fatal("did not fit")
	}
	if got[1] != 80 {
		t.Errorf("narrow column changed: %v", got)
	}
	if got[0] != got[2] || got[0] != got[3] {
		t.Errorf("wide columns differ: %v", got)
	}
	if math.Abs(float64(sum(got)-800)) > 0.01 {
		t.Errorf("fitted columns add up to %v, want 800", sum(got))
	}
}

// Columns that cannot fit even at the least width scroll sideways, and
// columns that already fit are left alone.
func TestFitColumnsLimits(t *testing.T) {
	if _, ok := fitColumns([]float32{200, 200, 200, 200}, 300, 96); ok {
		t.Error("four columns of 96 or more fitted in 300")
	}
	in := []float32{100, 120, 90}
	got, ok := fitColumns(in, 400, 96)
	if !ok || !slices.Equal(got, in) {
		t.Errorf("columns that fit became %v (%v)", got, ok)
	}
	if &got[0] == &in[0] {
		t.Error("fitted columns share the input's memory")
	}
}

// With a table a hair wider than the view, the short columns keep the width
// their text takes on one line, and the widest gives way.
func TestTableFillWidthKeepsShortCellsOnOneLine(t *testing.T) {
	const src = "| Package | Duration | Status | Notes |\n|---|---|---|---|\n" +
		"| internal/ui/chat/markdown/renderers | 0.412s | ✅ pass | covers the wide table layout and balancing heuristics |\n"
	columns := func(fill bool) map[string]float32 {
		tt := ui.NewTester(func() {
			th := DefaultTheme(ui.Current().Theme())
			th.TableFillWidth = fill
			View(src, &Options{Theme: th})
		}, 700, 600)
		tt.Frame()
		w := map[string]float32{}
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleColumnHeader {
				w[n.Name] = n.Bounds.W
			}
		}
		return w
	}
	free, filled := columns(false), columns(true)
	if len(free) != 4 || len(filled) != 4 {
		t.Fatalf("columns %v and %v", free, filled)
	}
	for _, name := range []string{"Duration", "Status"} {
		if d := filled[name] - free[name]; d < -0.1 || d > 0.1 {
			t.Errorf("%s is %.1f DIPs wide, its text takes %.1f", name, filled[name], free[name])
		}
	}
	if filled["Notes"] >= free["Notes"] {
		t.Errorf("the widest column did not give way: %.1f of %.1f", filled["Notes"], free["Notes"])
	}
}

// In a narrow view the wordier column is the wider one, and columns that
// cannot fit at their least width are left to scroll.
func TestShareColumns(t *testing.T) {
	got, ok := shareColumns([]float32{260, 900}, 360, 90)
	if !ok || math.Abs(float64(sum(got)-360)) > 0.01 {
		t.Fatalf("shared %v (%v), want 360 in all", got, ok)
	}
	if got[1] <= got[0] || got[0] < 90 {
		t.Errorf("the wordier column is not the wider one: %v", got)
	}
	got, ok = shareColumns([]float32{40, 800}, 360, 90)
	if !ok || got[0] != 40 || got[1] != 320 {
		t.Errorf("a short column beside a long one became %v", got)
	}
	got, ok = shareColumns([]float32{60, 120}, 360, 90)
	if !ok || got[0] != 120 || got[1] != 240 {
		t.Errorf("short columns did not fill the view: %v", got)
	}
	if _, ok := shareColumns([]float32{200, 200, 200, 200}, 320, 90); ok {
		t.Error("four columns of 90 or more fitted in 320")
	}
}

func TestTableFillsNarrowView(t *testing.T) {
	const src = "| Tried | Result |\n|---|---|\n" +
		"| Fit the outline frame by frame | The near and far legs look the same, so they swap and every clip needs hours of fixing |\n"
	tt := ui.NewTester(func() {
		th := DefaultTheme(ui.Current().Theme())
		th.TableFillWidth = true
		th.TableMaxColumn = 8
		View(src, &Options{Theme: th})
	}, 361, 600)
	var right float32
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleTable {
			right = n.Bounds.W
		}
	}
	if right < 355 || right > 361 {
		t.Errorf("table is %.1f DIPs wide in a view of 361", right)
	}
}

// A table of many columns that would fit only by crushing its widest one
// into a sliver scrolls instead.
func TestTableScrollsRatherThanCrushAColumn(t *testing.T) {
	if readable([]float32{250, 100, 100}, []float32{120, 100, 100}, 170) {
		t.Error("a column of 250 narrowed to 120 passed as readable")
	}
	if !readable([]float32{400, 100}, []float32{300, 100}, 170) {
		t.Error("a column of 400 narrowed to 300 was rejected")
	}
}
