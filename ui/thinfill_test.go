package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestThinLinesShowWhereverTheyFall: a box thinner than a pixel, as a line
// between two parts is, draws a pixel at any offset.
func TestThinLinesShowWhereverTheyFall(t *testing.T) {
	for _, high := range []float32{0.5, 0.75, 1} {
		for _, above := range []float32{10, 10.25, 10.5, 10.6, 10.75, 10.9} {
			tt := NewTester(func() {
				Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Hex("#ffffff"))).Children(func() {
					Box().Style(style.Height(above), style.NoShrink(true))
					Box().Style(style.Height(high), style.Width(style.Fill), style.NoShrink(true), style.Background(style.Hex("#000000")))
				})
			}, 40, 40)
			im, dark := tt.Image(), 0
			for y := range 40 {
				if r, _, _, _ := im.At(20, y).RGBA(); r < 0x8000 {
					dark++
				}
			}
			if dark != 1 {
				t.Errorf("a line %v high, %v down, draws %d pixels", high, above, dark)
			}
		}
	}
}
