package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// TestSelectableContainerFocusesText: as before 1.0, a press on a text of
// a Selectable container gives the focus to that text, which assistive
// technology reads, not to an unnamed group around it; the container's
// keys still select all and copy.
func TestSelectableContainerFocusesText(t *testing.T) {
	var box Element
	tt := NewTester(func() {
		Column().Style(style.Padding(10), style.Gap(8)).Children(func() {
			Button("Before")
			box = Column().Selectable().Children(func() {
				Text("First paragraph")
				Text("Second paragraph")
			})
		})
	}, 300, 200)
	tt.Click("Before")
	tt.Click("Second paragraph")
	if !tt.Focused("Second paragraph") {
		t.Error("the text pressed does not have the focus")
	}
	for _, a := range tt.AccessAll() {
		if a.Focused && a.Name != "Second paragraph" {
			t.Errorf("assistive technology reads %v %q as focused", a.Role, a.Name)
		}
	}
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if got := tt.Clipboard(); got != "First paragraph\nSecond paragraph" {
		t.Errorf("Cmd+A, Cmd+C copied %q", got)
	}
	if len(box.SelectedTexts()) != 2 {
		t.Errorf("selected %d texts", len(box.SelectedTexts()))
	}
}

// TestSelectableContainerTakesFocusBack: the text with the focus going,
// its container takes the focus back, and its keys still copy.
func TestSelectableContainerTakesFocusBack(t *testing.T) {
	shown := NewSignal(true)
	var box Element
	tt := NewTester(func() {
		box = Column().Selectable().Children(func() {
			Show(shown, func() { Text("Going") })
			Text("Staying")
		})
	}, 300, 200)
	tt.Click("Going")
	shown.Set(false)
	tt.Frame()
	tt.Frame()
	if tt.e.focused != box.id {
		t.Fatalf("the focus is on %d, not the container %d", tt.e.focused, box.id)
	}
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if got := tt.Clipboard(); got != "Staying" {
		t.Errorf("Cmd+A, Cmd+C copied %q", got)
	}
}

// What holds a Selectable container does not see the focus leave as the text
// that had it goes and the container takes it back: nobody moved it.
func TestSelectableContainerKeepsFocusWithin(t *testing.T) {
	shown := NewSignal(true)
	var outer Element
	var heard []bool
	tt := NewTester(func() {
		outer = Column().Children(func() {
			Column().Selectable().Children(func() {
				Show(shown.Get, func() { Text("goes away") })
				Text("stays")
			})
		})
		Watch(outer.FocusWithin, func(in, _ bool) { heard = append(heard, in) })
	}, 400, 200)
	if err := tt.Click("goes away"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	shown.Set(false)
	tt.Frame()
	tt.Frame()
	if !outer.FocusWithin() {
		t.Fatal("the container did not take the focus back")
	}
	if !slices.Equal(heard, []bool{false, true}) {
		t.Fatalf("heard %v, want the focus coming once", heard)
	}
}
