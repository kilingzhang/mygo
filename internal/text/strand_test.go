package text

import "testing"

func TestStrandsPunctuation(t *testing.T) {
	for _, c := range []struct {
		text       string
		start, end int
		want       bool
	}{
		// A word cut right before the full stop that ends the sentence.
		{"see table_layout_engine.go. Then", 4, 26, true},
		{"see table_layout_engine.go.", 4, 26, true},
		{"call foo(bar), then", 5, 12, true},
		{"a long_name; b", 2, 11, true},
		// An extension's dot and a decimal point start a word, not end one.
		{"table_layout_engine.go now", 0, 19, false},
		{"version 1.5 is out", 0, 9, false},
		// A break at a space, and a line that is the last.
		{"see . here", 0, 4, false},
		{"see table_layout_engine.go.", 4, 27, false},
		// Not enough of the word to take a rune from, or a bracket opening
		// before the mark.
		{"a. b", 0, 1, false},
		{"(. b", 0, 1, false},
		// A rune that may be one of a grapheme.
		{"café. Then", 0, 4, false},
	} {
		text := []rune(c.text)
		if got := strandsPunctuation(text, shapedLine{start: c.start, end: c.end}); got != c.want {
			t.Errorf("strandsPunctuation(%q, [%d,%d)) = %v, want %v", c.text, c.start, c.end, got, c.want)
		}
	}
}
