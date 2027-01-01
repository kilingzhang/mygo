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
// The package's own signals, as an element's size, whether the pointer is
// over it or how far a list is scrolled, change without it, and so does
// what a Placer places. What runs with every frame does not call
// it, AnimationFrame's functions and those that wait for a frame to be
// shown, nor does mygo.RunOnMain: they write the signal themselves. A
// Tester calls it before each Frame and Advance too, as a test may change
// the state itself. nil ends it. Set it as the app starts, before its
// windows.
func AfterHandlers(fn func()) { afterHandlers = fn }

// noAfterHandlers says that the handler that runs asked for nothing after it.
var noAfterHandlers bool

// SkipAfterHandlers has what AfterHandlers set not run after the event handler
// that calls it: one that runs with every move of the pointer and changed nothing
// but signals. Outside a handler it does nothing.
func SkipAfterHandlers() { noAfterHandlers = true }

// handleFrame is handle for what runs with every frame, and for what only sets a
// signal of the package itself. It may run within a handler of the app, which
// still has AfterHandlers' function run after it if fn skips that.
func (e *engine) handleFrame(fn func()) {
	defer e.ctx.enter()()
	defer func(outer bool) { noAfterHandlers = outer }(noAfterHandlers)
	reactive.Handle(fn)
}

// handleScroll runs fn, which scrolls x: a handler of the app where that is its
// OnScroll, and the package's own where a list or a text moves what it shows.
func (e *engine) handleScroll(x *nodeExt, fn func()) {
	if x.scroll.appScroll {
		e.handle(fn)
		return
	}
	e.handleFrame(fn)
}

// stateMayHaveChanged is a handler that did nothing.
func (t *Tester) stateMayHaveChanged() {
	if afterHandlers != nil {
		t.e.handle(func() {})
	}
}
