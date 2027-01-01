package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// The row of Stage stands still while something comes into a row below it whose
// height is only known once it was laid out, as that of a list in it is, and
// goes there step by step.
func TestStageStandsWhileARowOpens(t *testing.T) {
	open := NewSignal(false)
	tt := NewTester(func() {
		List([]int{0, 1, 2, 3, 4, 5, 6}, func(i int) int { return i }, func(i int, _ ListRow) {
			if i != 5 {
				Box().Label("row " + string(rune('0'+i))).Role(RoleRegion).Style(style.Height(60))
				return
			}
			Column().Children(func() {
				Box().Style(style.Height(30))
				Show(open, func() {
					Column().Style(Animate(&Transition{Animation: Animation{Duration: 300 * time.Millisecond}, Height: true}), style.Overflow(style.ClipY)).Children(func() {
						List([]int{0}, func(i int) int { return i }, func(int, ListRow) { Box().Style(style.Height(120)) }).
							EstimatedRowHeight(30).Style(style.Overflow(style.Visible))
					})
				})
			})
		}).FollowEnd().Stage(func() (int, float32, bool) { return 4, 0, true }).Style(style.Height(300))
	}, 200, 300)
	defer tt.Close()
	tt.Advance(time.Second)
	place := func() float32 {
		at, ok := tt.AccessNamed("row 4")
		if !ok {
			t.Fatal("the row is out of view")
		}
		return at.UnclippedBounds.Y
	}
	if y := place(); y != 0 {
		t.Fatalf("it stands at %v", y)
	}
	open.Set(true)
	for range 30 {
		tt.Frame()
		if y := place(); y != 0 {
			t.Fatalf("it moved to %v", y)
		}
	}
}
