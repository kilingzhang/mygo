package ui

import "github.com/egoist/mygo/internal/reactive"

// afterHandlers is what AfterHandlers set, nil for nothing.
var afterHandlers func()

// AfterHandlers has fn run after each event handler of the app, in the
// handler's batch: a click, a key, a text typed, a timer, what
// Context.Post sent. It is for an app that keeps state in plain fields
// next to its signals, whose handlers change them without saying so: fn
// writes the signal that what shows them reads, once for all of them.
//
//	var changes ui.Signal[int]
//	ui.AfterHandlers(func() { changes.Update(func(n int) int { return n + 1 }) })
//
// The package's own signals, as an element's size or whether the pointer
// is over it, change without it. What runs with every frame does not call
// it, AnimationFrame's functions and those that wait for a frame to be
// shown, nor does mygo.RunOnMain: they write the signal themselves. A
// Tester calls it before each Frame and Advance too, as a test may change
// the state itself. nil ends it. Set it as the app starts, before its
// windows.
func AfterHandlers(fn func()) { afterHandlers = fn }

// handleFrame is handle for what runs with every frame, and for what only sets a
// signal of the package itself.
func (e *engine) handleFrame(fn func()) {
	defer e.ctx.enter()()
	reactive.Handle(fn)
}

// stateMayHaveChanged is a handler that did nothing.
func (t *Tester) stateMayHaveChanged() {
	if afterHandlers != nil {
		t.e.handle(func() {})
	}
}
