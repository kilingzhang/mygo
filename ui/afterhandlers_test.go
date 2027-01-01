package ui

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

func TestAfterHandlers(t *testing.T) {
	var changes Signal[int]
	runs := 0
	AfterHandlers(func() { runs++; changes.Update(func(n int) int { return n + 1 }) })
	defer AfterHandlers(nil)

	name, reads := "one", 0
	tt := NewTester(func() {
		Column().Children(func() {
			Text(func() string { changes.Get(); reads++; return name })
			Button("Rename").OnClick(func() { name = "two" })
			Button("Later").OnClick(func() {
				Current().After(time.Second, func() { name = "three" })
			})
		})
	}, 300, 200)

	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("two") {
		t.Fatalf("a click's change is not shown: %v", tt.Texts())
	}
	if err := tt.Click("Later"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("three") {
		t.Fatalf("a timer's change is not shown: %v", tt.Texts())
	}
	name = "four"
	tt.Frame()
	if !tt.HasText("four") {
		t.Fatalf("the test's own change is not shown: %v", tt.Texts())
	}
	if tt.FrameRequested() {
		t.Fatal("a window at rest asks for frames")
	}
	before := runs
	tt.frameAt(tt.now.Add(refresh))
	if runs != before {
		t.Fatal("a frame alone counts as a handler")
	}
}

// TestSkipAfterHandlers has only the handler that asked for it followed by
// nothing.
func TestSkipAfterHandlers(t *testing.T) {
	runs := 0
	AfterHandlers(func() { runs++ })
	defer AfterHandlers(nil)

	var pressed Signal[bool]
	tt := NewTester(func() {
		SkipAfterHandlers() // in no handler
		Watch(pressed.Get, func(bool, bool) { SkipAfterHandlers() })
		Column().Children(func() {
			Button("Quiet").OnClick(func() { pressed.Set(true); SkipAfterHandlers() })
			Button("Loud").OnClick(func() {})
		})
	}, 300, 200)
	count := func(label string) int {
		t.Helper()
		before := runs
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		return runs - before
	}
	loud := count("Loud")
	if quiet := count("Quiet"); quiet != loud-1 {
		t.Fatalf("a click that asked for nothing after it has %d, another %d", quiet, loud)
	}
	if again := count("Loud"); again != loud {
		t.Fatalf("the click after it has %d, want %d", again, loud)
	}
}

// TestScrollingAListIsNoHandler has a list that scrolls followed by nothing, and
// an OnScroll of the app's by what AfterHandlers set.
func TestScrollingAListIsNoHandler(t *testing.T) {
	runs := 0
	AfterHandlers(func() { runs++ })
	defer AfterHandlers(nil)

	rows := make([]int, 500)
	for i := range rows {
		rows[i] = i
	}
	scrolled := func(many, heard bool) int {
		tt := NewTester(func() {
			box := Box().Style(style.Height(100)).Children(func() {
				if !many {
					return
				}
				List(rows, func(i int) int { return i }, func(i int, _ ListRow) { Text("row " + strconv.Itoa(i) + ".") }).Style(style.Height(100))
			})
			if heard {
				box.OnScroll(func(ScrollEvent) bool { return false })
			}
		}, 300, 100)
		defer tt.Close()
		tt.Frame()
		before := runs
		tt.Scroll(Point{50, 50}, 0, 3000)
		n := runs - before
		tt.Frame()
		if tt.HasText("row 0.") {
			t.Fatal("the list did not scroll")
		}
		return n
	}
	rest, quiet, heard := scrolled(false, false), scrolled(true, false), scrolled(true, true)
	if quiet != rest || heard != rest+1 {
		t.Fatalf("scrolling over nothing has %d, one that scrolls %d, and one under an OnScroll %d, want one more there only", rest, quiet, heard)
	}
}

// TestContextDo has one window look at another, from outside both.
func TestContextDo(t *testing.T) {
	var cs [2]*Context
	for i, w := range []float32{100, 300} {
		NewTester(func() { cs[i] = Current() }, w, 50)
	}
	var in, back *Context
	cs[0].Do(func() {
		cs[1].Do(func() { in = Current() })
		back = Current()
	})
	if in != cs[1] || back != cs[0] {
		t.Errorf("in Do the window is %p, and after it %p, want %p and %p", in, back, cs[1], cs[0])
	}
}
