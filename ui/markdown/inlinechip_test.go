package markdown

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

var (
	chipColor = ui.RGB(10, 20, 30)
	chipFill  = ui.RGBA(1, 2, 3, 40)
	chipLine  = ui.RGBA(4, 5, 6, 80)
)

func skillChip(text string) []InlineChip {
	at := strings.Index(text, "$slides")
	if at < 0 {
		return nil
	}
	return []InlineChip{{
		Raw: "$slides", Dest: "skill:slides", Start: at, End: at + len("$slides"),
		Color: chipColor, Background: chipFill, Border: chipLine,
		BorderWidth: 0.5, Radius: 7, PaddingX: 7, PaddingY: 3, Weight: 500,
	}}
}

// TestInlineChip shows a chip in the text a paragraph shows, in the style
// the app gave it, as an interactive token, and leaves the text around it
// as it was.
func TestInlineChip(t *testing.T) {
	src := "plan $slides now\n"
	o := &Options{
		InlineChip: skillChip,
		OnTokenClick: func(*ui.Context, InlineToken) {},
	}
	_, get := rvView(&src, o)
	st := get()
	var chip, before, after *ui.Span
	var tok *InlineToken
	for i := range st.paras {
		if !st.paras[i].ok {
			continue
		}
		for pi := range st.paras[i].p.pieces {
			pc := &st.paras[i].p.pieces[pi]
			if pc.token != nil && pc.token.Kind == TokenSkill {
				tok = pc.token
			}
			for si := range pc.spans {
				s := &pc.spans[si]
				switch s.Text {
				case "$slides":
					chip = s
				case "plan ":
					before = s
				case " now":
					after = s
				}
			}
		}
	}
	if chip == nil {
		t.Fatalf("expected a chip span in %q", src)
	}
	if chip.Text != "$slides" || chip.Color != chipColor || chip.Background != chipFill ||
		chip.BorderColor != chipLine || chip.BorderWidth != 0.5 || chip.Radius != 7 ||
		chip.PaddingX != 7 || chip.PaddingY != 3 || chip.Weight != 500 {
		t.Fatalf("chip span = %+v", *chip)
	}
	for _, s := range []*ui.Span{before, after} {
		if s == nil {
			t.Fatalf("expected the text around the chip, got %+v", st.paras)
		}
		if s.Background.A != 0 || s.BorderWidth != 0 || s.Color != (ui.Color{}) {
			t.Fatalf("text %q around the chip is styled: %+v", s.Text, *s)
		}
	}
	if tok == nil || tok.Kind != TokenSkill || tok.Raw != "$slides" || tok.Dest != "skill:slides" {
		t.Fatalf("expected a skill token, got %+v", tok)
	}
}

// TestInlineChipSkipsCodeAndLinks leaves a chip's text alone inside code and
// links, where it is written as code or already goes somewhere.
func TestInlineChipSkipsCodeAndLinks(t *testing.T) {
	for _, src := range []string{"`$slides`\n", "[$slides](x:slides)\n"} {
		o := &Options{InlineChip: skillChip, OnTokenClick: func(*ui.Context, InlineToken) {}}
		_, get := rvView(&src, o)
		st := get()
		for i := range st.paras {
			if !st.paras[i].ok {
				continue
			}
			for _, pc := range st.paras[i].p.pieces {
				if pc.token != nil && pc.token.Kind == TokenSkill {
					t.Fatalf("%q: a chip inside code or a link", src)
				}
				for _, s := range pc.spans {
					if s.Text == "$slides" && (s.Background == chipFill || s.BorderColor == chipLine) {
						t.Fatalf("%q: chip style inside code or a link: %+v", src, s)
					}
				}
			}
		}
	}
}
