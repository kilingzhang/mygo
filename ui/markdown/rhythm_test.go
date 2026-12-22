package markdown

import (
	"testing"

	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestGap(t *testing.T) {
	th := &Theme{BlockSpacing: 1, ItemSpacing: 0.25, FigureSpacing: 1.5}
	th.Headings[1] = HeadingStyle{Top: 2, Bottom: 0.5}
	text := &parser.Block{Kind: parser.Paragraph}
	code := &parser.Block{Kind: parser.CodeBlock}
	rule := &parser.Block{Kind: parser.ThematicBreak}
	head := &parser.Block{Kind: parser.Heading, Level: 2}
	for _, tc := range []struct {
		name       string
		prev, next *parser.Block
		want       float32
	}{
		{"paragraphs", text, text, 1},
		{"into a figure", text, code, 1.5},
		{"out of a figure", code, text, 1.5},
		{"around a rule", text, rule, 2},
		{"before a heading", text, head, 2},
		{"after a heading", head, text, 0.5},
		{"a figure after a heading stays with it", head, code, 0.5},
		{"heading after heading", head, head, 2},
	} {
		if got := th.Gap(tc.prev, tc.next); got != tc.want {
			t.Errorf("%s: gap %v, want %v", tc.name, got, tc.want)
		}
	}
	plain := &Theme{BlockSpacing: 0.75}
	if got := plain.Gap(text, code); got != 0.75 {
		t.Errorf("without FigureSpacing the gap is %v, want BlockSpacing", got)
	}
}
