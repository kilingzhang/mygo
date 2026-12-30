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
