package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A ScrollState tells that its container scrolls, whatever scrolls it, and that
// it rests again, without anything else happening in the window.
func TestScrollStateActive(t *testing.T) {
	containers := map[string]func(s *ScrollState){
		"list": func(s *ScrollState) { List(ints(200), self, textRow).RowHeight(20).TrackScroll(s) },
		"view": func(s *ScrollState) {
			ScrollView().TrackScroll(s).Style(style.Height(style.Fill)).Children(func() { Box().Style(style.Height(4000), style.NoShrink(true)) })
		},
	}
	at := Point{X: 100, Y: 200}
	ways := map[string]func(tt *Tester, s *ScrollState, active func(string)){
		"touchpad": func(tt *Tester, s *ScrollState, active func(string)) {
			tt.SendScroll(at, ScrollEvent{Precise: true, Phase: ScrollBegan})
			for range 3 {
				tt.SendScroll(at, ScrollEvent{DY: 40, Precise: true, Phase: ScrollMoved})
				tt.Frame()
			}
			active("with moving fingers")
			tt.Advance(time.Second)
			active("with fingers at rest")
			tt.SendScroll(at, ScrollEvent{Precise: true, Phase: ScrollEnded})
			for range 3 {
				tt.SendScroll(at, ScrollEvent{DY: 20, Precise: true, Momentum: true})
				tt.Frame()
			}
			active("with its momentum")
		},
		"wheel": func(tt *Tester, s *ScrollState, active func(string)) {
			tt.Wheel(at, 0, 120, false, 0)
			tt.Frame()
			active("as the wheel glides")
		},
		"finger": func(tt *Tester, s *ScrollState, active func(string)) {
			tt.FingerDown(at)
			for i := range 6 {
				tt.Advance(8 * time.Millisecond)
				tt.FingerMove(Point{X: 100, Y: 200 - float32(i+1)*20})
			}
			tt.Frame()
			active("under a finger")
			tt.FingerUp(Point{X: 100, Y: 80})
			tt.Frame()
			active("as it is flung")
		},
		"glide": func(tt *Tester, s *ScrollState, active func(string)) {
			s.ScrollTo(0, 900, Smooth)
			tt.Frame()
			tt.Frame()
			active("gliding")
		},
	}
	for name, container := range containers {
		for way, scrolls := range ways {
			t.Run(name+" "+way, func(t *testing.T) {
				s := NewScrollState()
				tt := NewTester(func() { container(s) }, 300, 400)
				defer tt.Close()
				if s.Active() {
					t.Fatal("it scrolls from the start")
				}
				scrolls(tt, s, func(when string) {
					if !s.Active() {
						t.Errorf("it rests %s", when)
					}
				})
				tt.Advance(6 * time.Second)
				if s.Active() || s.Y() == 0 {
					t.Errorf("in the end it scrolls %v, at %v", s.Active(), s.Y())
				}
			})
		}
	}
}
