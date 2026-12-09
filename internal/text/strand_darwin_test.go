package text

import (
	"strings"
	"testing"
)

// A file's name wider than the line breaks inside itself, and the full stop
// after it does not start a line alone, at any width.
func TestLongWordKeepsTheFullStopWithItsLetter(t *testing.T) {
	s := newSystem()
	const word = "table_layout_engine.go"
	text := "Edit internal/ui/chat/markdown/renderers/" + word + ". Then run the tests again."
	runes := []rune(text)
	for width := float32(100); width <= 400; width++ {
		l := s.Layout(Params{Text: text, Style: Style{Size: 14}, Width: width})
		for i, ln := range l.Lines {
			if i == 0 || ln.Start >= len(runes) {
				continue
			}
			prev := runes[ln.Start-1]
			// A mark that ends the word, not the dot of an extension.
			alone := ln.Start+1 >= len(runes) || runes[ln.Start+1] == ' ' || strings.ContainsRune(".,;:!?)", runes[ln.Start+1])
			if strings.ContainsRune(".,;:!?)", runes[ln.Start]) && alone && prev != ' ' {
				t.Fatalf("width %v: line %d starts with %q after %q", width, i, string(runes[ln.Start:min(ln.End, ln.Start+8)]), string(runes[l.Lines[i-1].Start:l.Lines[i-1].End]))
			}
		}
	}
}
