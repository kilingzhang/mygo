//go:build !ios

package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// pad is a view of 200 by 200 that scrolls down 300 and, with across, 300
// sideways, and a touchpad over it.
type pad struct {
	tt *Tester
	st *ScrollState
}

func newPad(across bool) pad {
	st := NewScrollState()
	over := style.Scroll
	w := style.Fill
	if across {
		over, w = style.ScrollBoth, 500
	}
	tt := NewTester(func() {
		ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(over)).TrackScroll(st).Children(func() {
			Box().Style(style.Width(w), style.Height(500), style.NoShrink(true))
		})
	}, 200, 200)
	tt.Frame()
	return pad{tt, st}
}

func (p pad) send(phase ScrollPhase, momentum bool, dx, dy float32) {
	p.tt.Advance(16 * time.Millisecond)
	p.tt.SendScroll(Point{100, 100}, ScrollEvent{DX: dx, DY: dy, Precise: true, Momentum: momentum, Phase: phase})
	p.tt.Frame()
}

// past is how far the content shows past its ends.
func (p pad) past() [2]float32 {
	f, _ := p.tt.e.touch.(*fingers)
	if f == nil {
		return [2]float32{}
	}
	var out [2]float32
	for _, o := range f.over {
		out[0], out[1] = out[0]+o.over[0], out[1]+o.over[1]
	}
	return out
}

func (p pad) rest(t *testing.T) {
	t.Helper()
	for range 200 {
		if p.past() == [2]float32{} {
			return
		}
		p.tt.Advance(16 * time.Millisecond)
	}
	t.Fatalf("still past its end by %v", p.past())
}

// Fingers pull content past its end less and less far, and it springs back
// as they lift, the momentum after scrolling nothing.
func TestTrackpadPullsPastTheEnd(t *testing.T) {
	p := newPad(false)
	p.send(ScrollBegan, false, 0, 0)
	p.send(ScrollMoved, false, 0, -30)
	first := p.past()[1]
	if first >= 0 || first <= -30 {
		t.Fatalf("30 past the top shows %v", first)
	}
	p.send(ScrollMoved, false, 0, -30)
	if second := p.past()[1]; second >= first || second-first <= first {
		t.Errorf("30 more shows %v after %v", second, first)
	}
	p.send(ScrollEnded, false, 0, 0)
	p.send(ScrollNoPhase, true, 0, -20)
	p.send(ScrollNoPhase, true, 0, 40)
	if y := p.st.Y(); y != 0 {
		t.Errorf("the momentum after a pull scrolled to %v", y)
	}
	p.rest(t)
}

// Pulled back, the content goes to its end first and scrolls on from there.
func TestTrackpadPullsBackAndOn(t *testing.T) {
	p := newPad(false)
	p.send(ScrollBegan, false, 0, 0)
	p.send(ScrollMoved, false, 0, -40)
	p.send(ScrollMoved, false, 0, 100)
	if p.past()[1] != 0 || p.st.Y() < 50 {
		t.Errorf("shows %v past its end, at %v", p.past()[1], p.st.Y())
	}
	p.send(ScrollEnded, false, 0, 0)
}

// Momentum that reaches the end bounces there and rests at it.
func TestTrackpadMomentumBounces(t *testing.T) {
	p := newPad(false)
	p.send(ScrollBegan, false, 0, 0)
	p.send(ScrollMoved, false, 0, 100)
	p.send(ScrollEnded, false, 0, 0)
	most := float32(0)
	for range 30 {
		p.send(ScrollNoPhase, true, 0, 40)
		most = max(most, p.past()[1])
	}
	if p.st.Y() != 300 || most <= 0 || most > 100 {
		t.Errorf("at %v, went %v past the end", p.st.Y(), most)
	}
	p.rest(t)
}

// A gesture down keeps down, though no fingers go straight, and one askew
// goes both ways.
func TestTrackpadKeepsToAnAxis(t *testing.T) {
	p := newPad(true)
	p.send(ScrollBegan, false, 0, 0)
	for range 10 {
		p.send(ScrollMoved, false, 3, 10)
	}
	if x, y := p.st.X(), p.st.Y(); x != 0 || y != 100 {
		t.Errorf("a gesture down went to %v, %v", x, y)
	}
	p.send(ScrollEnded, false, 0, 0)
	p.send(ScrollBegan, false, 0, 0)
	for range 10 {
		p.send(ScrollMoved, false, 10, 10)
	}
	if x := p.st.X(); x < 80 {
		t.Errorf("a gesture askew went %v across", x)
	}
}

// A wheel's notches stop at the end as they did.
func TestWheelStopsAtTheEnd(t *testing.T) {
	p := newPad(false)
	p.tt.SendScroll(Point{100, 100}, ScrollEvent{DY: -40})
	p.tt.Frame()
	if p.past() != [2]float32{} {
		t.Errorf("a wheel pulled the content %v past its end", p.past())
	}
}

// What follows a gesture hears which way it goes, and a window can ask
// whether something under the pointer scrolls that way itself.
func TestTraditionalScrollAndScrollableAt(t *testing.T) {
	var heard []bool
	var c *Context
	tt := NewTester(func() {
		c = Current()
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).OnScroll(func(ev ScrollEvent) bool {
			heard = append(heard, ev.Traditional)
			return true
		}).Children(func() {
			ScrollView().Style(style.Width(200), style.Height(100), style.Overflow(style.ScrollX)).Children(func() {
				Box().Style(style.Width(500), style.Height(50), style.NoShrink(true))
			})
		})
	}, 200, 200)
	tt.Frame()
	tt.SendScroll(Point{100, 150}, ScrollEvent{DX: 5, Precise: true, Traditional: true})
	tt.SendScroll(Point{100, 150}, ScrollEvent{DX: 5, Precise: true})
	if len(heard) != 2 || !heard[0] || heard[1] {
		t.Errorf("heard %v", heard)
	}
	if !c.ScrollableAt(Point{100, 50}, style.Horizontal) || c.ScrollableAt(Point{100, 50}, style.Vertical) || c.ScrollableAt(Point{100, 150}, style.Horizontal) {
		t.Error("what scrolls sideways is not where it is")
	}
}

// A press on a scroll bar's track goes to the spot where the desktop says
// so, or a page on; Alt does the other.
func TestScrollbarClickJumps(t *testing.T) {
	for _, tc := range []struct {
		jumps bool
		mods  Modifiers
		want  float32
	}{{true, 0, 300}, {false, 0, 180}, {true, Alt, 180}, {false, Alt, 300}} {
		p := newPad(false)
		p.tt.SetPreferences(Preferences{AlwaysShowScrollbars: true, ScrollbarClickJumps: tc.jumps})
		p.tt.Frame()
		p.tt.Press(Point{197, 194}, tc.mods)
		p.tt.Frame()
		p.tt.Release(Point{197, 194})
		for range 60 {
			p.tt.Advance(16 * time.Millisecond)
		}
		if y := p.st.Y(); y < tc.want-6 || y > tc.want+6 {
			t.Errorf("jumps %v with %v: at %v, want about %v", tc.jumps, tc.mods, y, tc.want)
		}
	}
}

// With smooth scrolling off, a notch scrolls at once.
func TestWheelWithoutAnimation(t *testing.T) {
	p := newPad(false)
	p.tt.SetPreferences(Preferences{DisableScrollAnimation: true})
	p.tt.SendScroll(Point{100, 100}, ScrollEvent{DY: 60})
	if y := p.st.Y(); y != 60 {
		t.Errorf("a notch of 60 went %v at once", y)
	}
}
