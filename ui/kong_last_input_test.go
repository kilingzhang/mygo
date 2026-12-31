package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// LastInput tells of what the user did, whoever took it, and of nothing else.
func TestLastInput(t *testing.T) {
	var c *Context
	text := NewSignal("")
	tt := NewTester(func() {
		c = Current()
		TextInput(text)
		ScrollView().Style(style.Height(100)).OnScroll(func(ScrollEvent) bool { return true }).Children(func() {
			Box().Style(style.Height(500))
		})
	}, 300, 200)
	if !c.LastInput().IsZero() {
		t.Error("it tells of input before there was any")
	}
	for name, do := range map[string]func(){
		"a move":   func() { tt.MoveTo(Point{X: 20, Y: 90}) },
		"a press":  func() { tt.ClickAt(Point{X: 20, Y: 10}) },
		"a scroll": func() { tt.Scroll(Point{X: 20, Y: 90}, 0, 20) },
		"a key":    func() { tt.Key(0, KeyDown) },
		"text":     func() { tt.Type("a") },
	} {
		tt.Advance(time.Minute)
		was := tt.Now()
		do()
		if c.LastInput().Before(was) {
			t.Errorf("%s is no input: %v ago", name, was.Sub(c.LastInput()))
		}
	}
	was := c.LastInput()
	tt.Advance(time.Minute)
	if c.LastInput() != was {
		t.Error("time that goes by is input")
	}
}
