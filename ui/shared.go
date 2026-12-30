package ui

import "github.com/egoist/mygo/internal/reactive"

// Shared is a value a part of a view hands to all that is made inside it,
// however deep and however late, without passing it from function to
// function: how a list tells its rows, whichever component makes them, that
// they are in one. It is what Solid and React call a context.
//
//	var inCard = ui.NewShared(false)
//
//	func card(fn func()) {
//		ui.Column().Children(func() { inCard.With(true, fn) })
//	}
//	func heading() {
//		if inCard.Value() { … }
//	}
//
// Give it a signal, or a struct of them, for what changes while the part
// shows.
type Shared[T any] struct{ outside T }

// NewShared returns a Shared whose value outside any With is outside.
func NewShared[T any](outside T) *Shared[T] { return &Shared[T]{outside: outside} }

// With runs fn, and hands v to what it makes, now and as its branches, rows
// and overlays are made later. A With inside takes the place of one around it.
func (s *Shared[T]) With(v T, fn func()) { reactive.Provide(s, v, fn) }

// Value returns the value of the innermost With around what is being made, or
// around the binding, memo or effect running. A handler runs outside all of
// them: take the value in the view.
func (s *Shared[T]) Value() T {
	if v, ok := reactive.Provided(s); ok {
		return v.(T)
	}
	return s.outside
}
