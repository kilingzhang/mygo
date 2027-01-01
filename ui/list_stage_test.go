package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A chat: the message just sent stands at the top with room below it, while the
// answer grows, also out of the view.
func TestListStage(t *testing.T) {
	items := NewSignalFunc(ints(40), nil)
	answer := NewSignal(20)
	sent := 30
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, func(i int, r ListRow) {
			if i < 39 {
				Box().Style(style.Height(20))
				return
			}
			Box().Style(style.Dynamic(func() style.Attr { return style.Height(float32(answer.Get())) }))
		}).RowStyle(laFlat).FollowEnd().Stage(func() (int, float32, bool) { return sent, 5, sent >= 0 }).
			FollowAnimation(Animation{Duration: 200 * time.Millisecond, Ease: Linear}, func() bool { return false })
	}, 300, 400)
	// at checks that row i is y below the top of the view.
	at := func(what string, i int, y float32) {
		t.Helper()
		if r, ok := rowBox(l, i); !ok || abs32(r.Y-l.Bounds().Y-y) > 0.01 {
			t.Fatalf("%s: row %d is at %v (%v), want %v", what, i, r.Y-l.Bounds().Y, ok, y)
		}
	}
	at("the end of a chat, with room", 30, -5)
	if !l.AtEnd() || !l.Staged() {
		t.Fatalf("at the end %v, staged %v", l.AtEnd(), l.Staged())
	}
	for h := 40; h < 900; h += 60 {
		answer.Set(h)
		tt.Frame()
		at("the answer grows", 30, -5)
	}
	if l.AtEnd() || !l.Staged() {
		t.Fatalf("the answer is longer than the view: at the end %v, staged %v", l.AtEnd(), l.Staged())
	}
	// Scrolled to its end, the list follows it.
	tt.Scroll(Point{100, 200}, 0, 10_000)
	answer.Set(1000)
	tt.Frame()
	if end, bottom, ok := lastRowEnd(l); !ok || abs32(end-bottom) > 0.01 {
		t.Fatalf("followed on: the answer ends at %v (%v), want %v", end, ok, bottom)
	}
	// Scrolled up, it stays.
	tt.Scroll(Point{100, 200}, 0, -300)
	answer.Set(1100)
	tt.Frame()
	if l.AtEnd() {
		t.Fatal("followed on after it was scrolled up")
	}
	// A shorter answer leaves room again, and the next message takes it over.
	answer.Set(20)
	tt.Frame()
	at("the answer is short again", 30, -5)
	sent = 35
	l.GlideToEnd()
	tt.Frame()
	at("as the glide starts", 30, -5)
	tt.Advance(84 * time.Millisecond)
	at("on the way", 30, -55)
	tt.Advance(time.Second)
	at("arrived", 35, -5)
	// Without a row to hold, the end is that of the rows.
	sent = -1
	l.ScrollToEnd()
	tt.Frame()
	if end, bottom, ok := lastRowEnd(l); !ok || abs32(end-bottom) > 0.01 {
		t.Fatalf("no row held: the last ends at %v (%v), want %v", end, ok, bottom)
	}
	checkRows(t, l)
}

// GlideToEnd with the rows that came in the same change: they come up from
// below, and of a long way only the last view shows.
func TestListGlideToEnd(t *testing.T) {
	items := NewSignalFunc(ints(50), nil)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, textRow).RowHeight(20).FollowEnd().
			FollowAnimation(Animation{Duration: 200 * time.Millisecond, Ease: Linear}, func() bool { return false })
	}, 300, 400)
	items.Set(ints(52))
	tt.Frame()
	if end, bottom, ok := lastRowEnd(l); !ok || abs32(end-bottom) > 0.01 {
		t.Fatalf("rows that do not glide: the last ends at %v (%v), want %v", end, ok, bottom)
	}
	items.Set(ints(54))
	l.GlideToEnd()
	tt.Frame()
	if r, ok := rowBox(l, 51); !ok || abs32(r.Y+r.H-400) > 0.01 {
		t.Fatalf("as the glide starts row 51 ends at %v, want 400", r.Y+r.H)
	}
	tt.Advance(time.Second)
	if !l.AtEnd() {
		t.Fatal("not at the end after the glide")
	}
	l.ScrollTo(0, style.Start)
	tt.Frame()
	l.GlideToEnd()
	tt.Frame()
	if first, _ := l.Visible(); first != 14 {
		t.Fatalf("a long way starts at row %d, want 14", first)
	}
	tt.Advance(time.Second)
	if !l.AtEnd() {
		t.Fatal("not at the end after the long way")
	}
	if y := l.RowTop(3); y != 60 {
		t.Errorf("row 3 is %v below the first", y)
	}
	if at := l.RowAt(30); at != 35 {
		t.Errorf("row %d is 30 below the top, want 35", at)
	}
}

// FollowWhile keeps a list at its end from following it.
func TestListFollowWhile(t *testing.T) {
	items := NewSignalFunc(ints(50), nil)
	follows := false
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, textRow).RowHeight(20).FollowEnd().FollowWhile(func() bool { return follows })
	}, 300, 400)
	l.ScrollToEnd()
	tt.Frame()
	first, _ := l.Visible()
	items.Set(ints(55))
	tt.Frame()
	if now, _ := l.Visible(); now != first {
		t.Fatalf("it went on from row %d to %d", first, now)
	}
	follows = true
	l.ScrollToEnd()
	tt.Frame()
	items.Set(ints(60))
	tt.Frame()
	if !l.AtEnd() {
		t.Fatal("it does not follow its end")
	}
}

// KeepBelow: older rows come in under the one at the top of the list, and what
// was read stays where it is, also in a list scrolled to its top.
func TestListKeepBelow(t *testing.T) {
	older := func(from int) []int { // 1000 is the button over the rows
		list := []int{1000}
		for i := from; i < 100; i++ {
			list = append(list, i)
		}
		return list
	}
	items := NewSignalFunc(older(60), nil)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, func(i int, r ListRow) { Box().Style(style.Height(varied(i))) }).RowStyle(laFlat).
			KeepBelow(func(i int) bool { return i == 1000 })
	}, 300, 400)
	place := func(item int) float32 {
		t.Helper()
		for i, it := range items.Get() {
			if it == item {
				r, ok := rowBox(l, i)
				if !ok {
					t.Fatalf("the row of %d is not made", item)
				}
				return r.Y
			}
		}
		t.Fatalf("there is no %d", item)
		return 0
	}
	for _, step := range []struct {
		scroll float32
		from   int
		row    int
	}{{0, 40, 60}, {-10_000, 20, 40}, {0, 19, 40}, {300, 5, 55}} {
		tt.Scroll(Point{100, 200}, 0, step.scroll)
		tt.Frame()
		was := place(step.row)
		items.Set(older(step.from))
		tt.Frame()
		if now := place(step.row); abs32(now-was) > 0.01 {
			t.Errorf("rows from %d on: that of %d moved from %v to %v", step.from, step.row, was, now)
		}
		checkRows(t, l)
	}
	// Rows that only change, or come below, move nothing.
	tt.Scroll(Point{100, 200}, 0, -10_000)
	was := place(1000)
	items.Set(append(older(5), 2000))
	tt.Frame()
	if now := place(1000); now != was {
		t.Errorf("the row at the top moved from %v to %v", was, now)
	}
}

// The row can stand below the top too, under the end of the one before it.
func TestListStageBelowTheTop(t *testing.T) {
	answer := NewSignal(20)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(NewSignalFunc(ints(3), nil), self, func(i int, r ListRow) {
			Box().Style(style.Dynamic(func() style.Attr {
				if i == 2 {
					return style.Height(float32(answer.Get()))
				}
				return style.Height(18)
			}))
		}).RowStyle(laFlat).FollowEnd().Stage(func() (int, float32, bool) { return 1, -10, true })
	}, 300, 400)
	for _, h := range []int{20, 300, 900} {
		answer.Set(h)
		tt.Frame()
		if r, ok := rowBox(l, 1); !ok || abs32(r.Y-l.Bounds().Y-10) > 0.01 || !l.Staged() {
			t.Fatalf("an answer of %d: the row is at %v (%v), staged %v", h, r.Y-l.Bounds().Y, ok, l.Staged())
		}
	}
	checkRows(t, l)
}

// A list held back at its end goes on following it after that.
func TestListFollowsAfterAPause(t *testing.T) {
	items, follows := NewSignalFunc(ints(50), nil), false
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, textRow).RowHeight(20).FollowEnd().FollowWhile(func() bool { return follows })
	}, 300, 400)
	l.ScrollToEnd()
	tt.Frame()
	items.Set(append(ints(49), 60)) // laid out again while it is held back
	tt.Frame()
	follows = true
	items.Set(ints(60))
	tt.Frame()
	if !l.AtEnd() {
		t.Fatal("it does not go on")
	}
}
