package ui

import "testing"

// Frames counts the frames shown, also where nothing waits for one.
func TestContextFrames(t *testing.T) {
	var c *Context
	n := NewSignal(0)
	tt := NewTester(func() {
		c = Current()
		Text(NewMemo(func() string { return string(rune('a' + n.Get())) }))
	}, 100, 100)
	defer tt.Close()
	was := c.Frames()
	n.Set(1)
	if c.Frames() != was {
		t.Error("a change counts before its frame")
	}
	tt.Frame()
	if c.Frames() != was+1 {
		t.Errorf("%d frames after one, was %d", c.Frames(), was)
	}
}
