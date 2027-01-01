package ui

import "testing"

// TestReplaceTextInWhatWasJustSet: a replacement is made in the text that the
// app set just before, in the same handler, and undo goes back to that.
func TestReplaceTextInWhatWasJustSet(t *testing.T) {
	v := NewSignal("before")
	var in *TextAreaElement
	tt := NewTester(func() { in = TextArea(v) }, 300, 200)
	tt.e.handle(func() {
		v.Set("a long text")
		in.ReplaceText(2, 6, "short")
	})
	tt.Frame()
	if got := v.Peek(); got != "a short text" {
		t.Errorf("the text is %q", got)
	}
	in.Focus()
	tt.Key(Cmd, KeyZ)
	tt.Frame()
	if got := v.Peek(); got != "a long text" {
		t.Errorf("undone, the text is %q", got)
	}
}
