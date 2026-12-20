package markdown

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A list that runs from one digit into two keeps each number on one line:
// the numbers show with tabular figures, so their column is measured with
// them too, and "10." does not break into "1" over "0.".
func TestOrderedListNumbersStayOnOneLine(t *testing.T) {
	const src = "9. Review shows the wrong count.\n" +
		"10. The same question shows three times.\n" +
		"11. Opening a room shows an empty list.\n" +
		"12. A long conclusion is cut without an ellipsis.\n"
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, src, nil)
	}, 700, 400)
	nine, ok := tt.Find("9.")
	if !ok || nine.H == 0 {
		t.Fatalf("no 9. in %q", tt.Texts())
	}
	for _, s := range []string{"10.", "11.", "12."} {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("no %s in %q", s, tt.Texts())
		}
		if r.H > nine.H+1 {
			t.Errorf("%q is %.1f DIPs high, one line is %.1f", s, r.H, nine.H)
		}
	}
}

// A hundredth footnote keeps its "100." on one line too.
func TestFootnoteNumbersStayOnOneLine(t *testing.T) {
	var src strings.Builder
	src.WriteString("ref\n\ntext")
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&src, " a[^n%d]", i)
	}
	src.WriteString("\n\n")
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&src, "[^n%d]: note %d\n", i, i)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, src.String(), nil)
	}, 700, 8000)
	nine, ok := tt.Find("9.")
	if !ok || nine.H == 0 {
		t.Fatalf("no 9. in %q", tt.Texts())
	}
	r, ok := tt.Find("100.")
	if !ok {
		t.Fatal("no 100.")
	}
	if r.H > nine.H+1 {
		t.Errorf("\"100.\" is %.1f DIPs high, one line is %.1f", r.H, nine.H)
	}
}
