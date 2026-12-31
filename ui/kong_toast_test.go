package ui

import (
	"slices"
	"testing"
	"time"
)

// A toast that follows what it says is the same as another with its ID is
// added: its time starts anew, its action is the new one's, and only what
// changed is read out. Others are made anew.
func TestToastChangesInPlace(t *testing.T) {
	var c *Context
	made, ran := 0, ""
	tt := NewTester(func() {
		c = Current()
		ToastViewportBase(func(Element) {}, func(p ToastParts) {
			made++
			if p.ID == "still" {
				Text(p.Title)
				return
			}
			Text(func() string { return p.Now().Description })
			Show(func() bool { return p.Now().Action != "" }, func() {
				p.ActionButton().Children(func() { Text(func() string { return p.Now().Action }) })
			})
		})
	}, 400, 300)
	tt.UseScreenReader()
	say := func(v Toast) {
		handle(func() { c.AddToast(v) })
		tt.Frame()
	}
	say(Toast{ID: "load", Title: "Loading", Description: "10 %"})
	tt.Advance(3 * time.Second)
	say(Toast{ID: "load", Title: "Loading", Description: "60 %", Action: "Stop", OnAction: func() { ran += "stop" }})
	tt.Advance(3 * time.Second)
	if made != 1 || !tt.HasText("60 %") {
		t.Fatalf("made %d times, it says %q", made, tt.Texts())
	}
	if got := tt.Announcements(); !slices.Equal(got, []string{"Loading. 10 %", "60 % Stop"}) {
		t.Errorf("announced %q", got)
	}
	say(Toast{ID: "load", Title: "Loaded", Description: "all", Action: "Open", OnAction: func() { ran += "open" }})
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if ran != "open" || tt.HasText("all") || made != 1 {
		t.Errorf("ran %q, made %d times, texts %q", ran, made, tt.Texts())
	}

	say(Toast{ID: "still", Title: "one"})
	say(Toast{ID: "still", Title: "two"})
	if made != 3 || tt.HasText("one") || !tt.HasText("two") {
		t.Errorf("one that follows nothing: made %d times, texts %q", made, tt.Texts())
	}
}
