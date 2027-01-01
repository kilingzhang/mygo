package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// What is read in a row much higher than the list stays at its top as the
// list gets narrower and wider, and its text breaks into other lines: the
// paragraph at the top, and in the middle of it about the same line.
func TestListKeepsWhatIsReadAtAnotherWidth(t *testing.T) {
	width := NewSignal[float32](600)
	var l *ListElement[int, int]
	name := func(i, p int) string {
		return fmt.Sprintf("Row %d part %02d.", i, p) + strings.Repeat(" some more words", 20)
	}
	tt := NewTester(func() {
		Column().Style(style.Width(width), style.Height(style.Fill)).Children(func() {
			l = List(ints(5), self, func(i int, r ListRow) {
				Column().Style(style.Gap(10)).Children(func() {
					for p := range 20 {
						Text(name(i, p))
					}
				})
			}).Style(style.Grow(1), style.Padding(0))
		})
	}, 700, 400)
	at := func(s string) Rect {
		t.Helper()
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("%.14q is out of view at %v", s, width.Peek())
		}
		return r
	}
	l.ScrollTo(2, style.Start)
	tt.Frame()
	l.ScrollBy(10*(at(name(2, 1)).Y-at(name(2, 0)).Y) - 50)
	tt.Frame()
	for _, into := range []float32{-4, 0, 20} {
		l.ScrollBy(at(name(2, 10)).Y + into)
		tt.Frame()
		was := at(name(2, 10))
		for _, w := range []float32{400, 250, 500, 300, 600} {
			width.Set(w)
			tt.Frame()
			is := at(name(2, 10))
			want := was.Y
			if was.Y < 0 {
				want *= is.H / was.H
			}
			if d := is.Y - want; d < -1 || d > 1 {
				t.Errorf("%v into the paragraph, at width %v: it is at %v, want %v", into, w, is.Y, want)
			}
		}
	}
}
