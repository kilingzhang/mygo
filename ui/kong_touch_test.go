package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

func fingerTap(tt *Tester, x, y float32) {
	tt.Advance(time.Second)
	tt.FingerDown(Point{x, y})
	tt.FingerUp(Point{x, y})
	tt.Frame()
}

// A finger on what a button holds is on the button, however much of it that
// fills and whatever else takes a finger around it: a sheet to drag, a button
// next to it. A smaller control inside a card still takes a finger near it.
func TestTouchReachInsideButton(t *testing.T) {
	var fill, next, card, check int
	tt := NewTester(func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(40), style.Gap(20)).Draggable(NewSignal(Point{}), DraggableOptions{}).Children(func() {
			Row().Children(func() {
				ButtonBase().Style(style.Width(36), style.Height(36)).OnClick(func() { fill++ }).Children(func() {
					Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(200, 200, 200)), style.Align(style.Center), style.Justify(style.Center)).Children(func() { Text("x") })
				})
				ButtonBase().Style(style.Width(36), style.Height(36)).OnClick(func() { next++ })
			})
			ButtonBase().Style(style.Width(200), style.Height(60)).OnClick(func() { card++ }).Children(func() {
				Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					ButtonBase().Style(style.Width(12), style.Height(12)).OnClick(func() { check++ })
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	presses := 0
	for x := float32(41); x < 76; x += 2 {
		for y := float32(41); y < 76; y += 2 {
			fingerTap(tt, x, y)
			presses++
		}
	}
	if fill != presses || next != 0 {
		t.Errorf("of %d fingers inside the button, it took %d and the one next to it %d", presses, fill, next)
	}
	// The card is at 40, 96 and its checkbox in its middle, at 134, 120.
	fingerTap(tt, 140, 116)
	if check != 1 || card != 0 {
		t.Errorf("a finger nearly on the checkbox: checked %d, card %d", check, card)
	}
	fingerTap(tt, 60, 126)
	if check != 1 || card != 1 {
		t.Errorf("a finger on the card, far from the checkbox: checked %d, card %d", check, card)
	}
}

// A finger across moves what scrolls sideways while there is more of it that
// way, and at its end the Draggable around it.
func TestTouchDraggableAroundSidewaysScroll(t *testing.T) {
	for _, tc := range []struct {
		name  string
		at    float32 // of 300
		dx    float32
		drags bool
	}{
		{"at the start, back", 0, 60, true},
		{"at the start, on", 0, -60, false},
		{"between, back", 150, 60, false},
		{"between, on", 150, -60, false},
		{"at the end, back", 300, 60, false},
		{"at the end, on", 300, -60, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := NewScrollState()
			off := NewSignal(Point{})
			tt := NewTester(func() {
				Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draggable(off, DraggableOptions{Axis: style.Horizontal}).Children(func() {
					ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(st).Children(func() {
						Box().Style(style.Width(500), style.Height(100), style.NoShrink(true))
					})
				})
			}, 200, 200)
			tt.Frame()
			st.ScrollTo(tc.at, 0)
			tt.Frame()
			was := st.X()
			if was != tc.at {
				t.Fatalf("scrolled to %v, want %v", was, tc.at)
			}
			tt.FingerDown(Point{100, 50})
			tt.Advance(time.Millisecond)
			tt.FingerMove(Point{100 + tc.dx/2, 51})
			tt.Frame()
			tt.Advance(16 * time.Millisecond)
			tt.FingerMove(Point{100 + tc.dx, 51})
			tt.Frame()
			if dragged, scrolled := off.Peek().X != 0, st.X() != was; dragged != tc.drags || scrolled == tc.drags {
				t.Errorf("dragged %v, scrolled from %v to %v", off.Peek().X, was, st.X())
			}
			tt.FingerUp(Point{100 + tc.dx, 51})
		})
	}
}

// DraggableOptions.Where keeps a drag to a part of the element: a finger or a
// mouse elsewhere leaves it, and scrolls what is there.
func TestDraggableWhere(t *testing.T) {
	offset := NewSignal(Point{})
	scroll := NewScrollState()
	clicks := 0
	tt := NewTester(func() {
		Column().Style(style.Width(200), style.Height(300)).
			Draggable(offset, DraggableOptions{Axis: style.Vertical, Where: func(_, y float32) bool { return y <= 56 }}).
			Children(func() {
				ButtonBase().Style(style.Width(200), style.Height(40)).OnClick(func() { clicks++ })
				Box().Style(style.Width(200), style.Height(76))
				ScrollView().Style(style.Width(200), style.Height(184)).TrackScroll(scroll).Children(func() {
					Box().Style(style.Width(200), style.Height(900))
				})
			})
	}, 200, 400)
	stroke(tt, Point{100, 20}, 0, 0, 80)
	if at := offset.Peek().Y; at < 60 || clicks != 0 {
		t.Fatalf("a finger on its head took it %v down, and clicked %d times", at, clicks)
	}
	offset.Set(Point{})
	for range 60 {
		tt.Advance(16 * time.Millisecond)
	}
	stroke(tt, Point{100, 80}, 0, 0, 80)
	if at := offset.Peek(); at != (Point{}) {
		t.Errorf("a finger under its head took it to %v", at)
	}
	stroke(tt, Point{100, 200}, 0, 0, -80)
	stroke(tt, Point{100, 200}, 0, 0, 30)
	if at := offset.Peek(); at != (Point{}) || scroll.Y() == 0 {
		t.Errorf("a finger on its list took it to %v and scrolled the list %v", at, scroll.Y())
	}
	tt.PressButton(Point{100, 80}, 0, 1)
	tt.MoveTo(Point{100, 160})
	tt.ReleaseButton(Point{100, 160}, 0)
	if at := offset.Peek(); at != (Point{}) {
		t.Errorf("a mouse under its head took it to %v", at)
	}
	tt.PressButton(Point{100, 50}, 0, 1)
	tt.MoveTo(Point{100, 130})
	if at := offset.Peek(); at.Y != 80 {
		t.Errorf("a mouse on its head took it to %v", at)
	}
}

// A list in what a finger drags keeps the finger that goes its way, also one
// that rested on it first, and hands it on at its start.
func TestDraggableLeavesARestedFingerToItsList(t *testing.T) {
	offset := NewSignal(Point{})
	scroll := NewScrollState()
	tt := NewTester(func() {
		Column().Style(style.Width(200), style.Height(300)).
			Draggable(offset, DraggableOptions{Axis: style.Horizontal}).
			Children(func() {
				ScrollView().Style(style.Overflow(style.ScrollBoth), style.Width(200), style.Height(300)).TrackScroll(scroll).Children(func() {
					Box().Style(style.Width(900), style.Height(900))
				})
			})
	}, 200, 300)
	for _, rest := range []time.Duration{0, 200 * time.Millisecond} {
		scroll.ScrollTo(0, 0)
		offset.Set(Point{})
		tt.Advance(time.Second)
		stroke(tt, Point{150, 100}, rest, -80, 0)
		if at := offset.Peek(); at.X > 1 || at.X < -1 || scroll.X() < 40 {
			t.Errorf("a finger that rested %v and went left took it to %v and scrolled %v", rest, at, scroll.X())
		}
		scroll.ScrollTo(0, 0)
		tt.Advance(time.Second)
		stroke(tt, Point{50, 100}, rest, 80, 0)
		if at := offset.Peek(); at.X < 40 || scroll.X() != 0 {
			t.Errorf("a finger that rested %v and went right took it to %v and scrolled %v", rest, at, scroll.X())
		}
	}
}
