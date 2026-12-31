package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// The theme says the color of the caret of every text input, one in a dialog
// and one that says its own aside.
func TestThemeCaret(t *testing.T) {
	red, green := style.RGB(255, 0, 0), style.RGB(0, 255, 0)
	for _, mode := range []string{"window", "dialog", "own", "none"} {
		tt := NewTester(func() {
			th := *Current().Theme()
			if mode != "none" {
				th.Caret = red
			}
			Current().SetTheme(&th)
			field := func() Element {
				in := TextInput(NewSignal("abc"))
				in.Style(style.Width(100)).AutoFocus()
				return in.Element
			}
			switch mode {
			case "dialog":
				Dialog(NewSignal(true), func(Element) { field() })
			case "own":
				field().Style(style.CaretColor(green))
			default:
				field()
			}
		}, 300, 300)
		for range 30 {
			tt.Frame()
		}
		n := map[string]int{}
		m := tt.Image()
		for y := range m.Bounds().Dy() {
			for x := range m.Bounds().Dx() {
				switch r, g, b, _ := m.At(x, y).RGBA(); {
				case r > 0xc000 && g < 0x3000 && b < 0x3000:
					n["red"]++
				case g > 0xc000 && r < 0x3000 && b < 0x3000:
					n["green"]++
				}
			}
		}
		if red := mode == "window" || mode == "dialog"; red != (n["red"] > 5) || (mode == "own") != (n["green"] > 5) {
			t.Errorf("%s: the caret shows %v", mode, n)
		}
	}
}
