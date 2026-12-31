package ui

import (
	"testing"
	"time"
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
