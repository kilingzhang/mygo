package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A signal that a Placer's Place sets sizes a row of a list in the frame
// that placed it, as it does any element (TestPlaceSetsASignalInTheSameFrame).
func TestPlaceSizesTheRowOfAList(t *testing.T) {
	tt := NewTester(func() {
		List(ints(3), self, func(i int, r ListRow) {
			Column().Children(func() {
				room := NewSignal(float32(0))
				Box().Style(style.Position(style.Absolute), style.Insets(0)).Placer(placeFunc(func(w, _ float32) { room.Set(w) }))
				DynamicOn(func() bool { return room.Get() > 100 }, func(wide bool) {
					h := float32(90)
					if wide {
						h = 20
					}
					Textf("Row %d", i).Style(style.Height(h))
				})
			})
		}).Style(style.Height(400))
	}, 300, 400)
	for i, name := range []string{"Row 0", "Row 1", "Row 2"} {
		if r, ok := tt.Find(name); !ok || r.H != 20 || r.Y != float32(i*20) {
			t.Errorf("%s is at %v, want %d and 20 high", name, r, i*20)
		}
	}
}

// A list holds a point of a row that an element in it tells (HoldRow), as
// what stands above it in the same row grows.
func TestListHoldsAPointInARow(t *testing.T) {
	grow := NewSignal[float32](40)
	var line, row Element
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(1), self, func(i int, r ListRow) {
			row = r.Element()
			Column().Children(func() {
				for k := range 40 {
					el := Textf("Line %d", k).Style(style.Height(40))
					switch k {
					case 3:
						el.Style(style.Height(grow.Get))
					case 12:
						line = el
					}
				}
			})
		}).HoldRow(func() (int, float32, bool) { return 0, line.LayoutBounds().Y - row.LayoutBounds().Y, true }).
			Style(style.Height(400))
	}, 300, 400)
	// In view, then just above it.
	for _, down := range []float32{400, 100} {
		l.ScrollBy(down)
		tt.Frame()
		before := line.LayoutBounds().Y
		for _, h := range []float32{120, 20, 40} {
			grow.Set(h)
			tt.Frame()
			if y := line.LayoutBounds().Y; y != before {
				t.Errorf("with %v above it, the line went from %v to %v", h, before, y)
			}
		}
	}
}

// A list scrolled to its end shows it, or the row asked for, though its
// rows grow as they are placed there.
func TestListShowsTheEndOfRowsThatGrowAsTheyArePlaced(t *testing.T) {
	ways := map[string]func(*Tester, *ListElement[int, int], *ScrollState){
		"End": func(tt *Tester, _ *ListElement[int, int], _ *ScrollState) {
			tt.MoveTo(Point{X: 50, Y: 50})
			tt.Key(0, KeyEnd)
		},
		"ScrollToEnd": func(_ *Tester, l *ListElement[int, int], _ *ScrollState) { l.ScrollToEnd() },
		"ScrollTo":    func(_ *Tester, _ *ListElement[int, int], s *ScrollState) { s.ScrollTo(0, 1e6) },
	}
	for name, scroll := range ways {
		var l *ListElement[int, int]
		var place ScrollState
		tt := NewTester(func() {
			l = List(ints(60), self, func(i int, r ListRow) {
				Column().Children(func() {
					room := NewSignal(float32(0))
					Box().Style(style.Position(style.Absolute), style.Insets(0)).Placer(placeFunc(func(w, _ float32) { room.Set(w) }))
					Textf("Row %d", i).Style(style.Height(func() float32 {
						if room.Get() > 100 {
							return 90
						}
						return 40
					}))
				})
			}).EstimatedRowHeight(40).Style(style.Height(400))
			l.TrackScroll(&place)
		}, 300, 400)
		scroll(tt, l, &place)
		tt.Frame()
		if r, ok := tt.Find("Row 59"); !ok || r.Y != 310 {
			t.Errorf("%s: the last row is at %v, want 310", name, r)
		}
		if y, most := place.Y(), place.MaxY(); y != most {
			t.Errorf("%s: it scrolled to %v of %v", name, y, most)
		}
	}
}
