package markdown

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableRows says where the rows of a table are, as it changes too.
func TestTableRows(t *testing.T) {
	long := strings.Repeat("a cell of some length ", 20)
	src := ui.NewSignal("Text\n\n| Head | Second |\n|---|---|\n| One | " + long + " |\n| Two | b |\n")
	var v *ViewElement
	tt := ui.NewTester(func() { v = View(src, nil); v.Style(style.Width(400)) }, 400, 600)
	defer tt.Close()
	check := func(texts ...string) {
		t.Helper()
		rows := v.TableRows(2)
		if len(rows) != len(texts) {
			t.Fatalf("%d rows, want %d", len(rows), len(texts))
		}
		for k, text := range texts {
			cell, ok := tt.Find(text)
			if !ok || cell.Y < rows[k].Y || cell.Y+cell.H > rows[k].Y+rows[k].H {
				t.Errorf("row %d is at %v, and %q at %v", k, rows[k], text, cell)
			}
			if k > 0 && rows[k].Y < rows[k-1].Y+rows[k-1].H {
				t.Errorf("row %d at %v is over the one before it at %v", k, rows[k], rows[k-1])
			}
		}
	}
	check("Head", "One", "Two")
	src.Set("Text\n\n| Head | Second |\n|---|---|\n| One | short |\n| New | b |\n| Last | c |\n")
	tt.Frame()
	check("Head", "One", "New", "Last")
	if v.TableRows(1) != nil || v.TableRows(99) != nil {
		t.Error("a paragraph has rows")
	}
}
