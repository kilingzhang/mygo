package ui

import (
	"time"

	"github.com/egoist/mygo/internal/platform"
)

// trackpad gives the fingers on a Mac's touchpad the ends of what they
// scroll as macOS does: content goes past its end less and less far, springs
// back as they lift, and takes the momentum that reaches an end into the
// spring. Up to the ends, scrolling is the engine's. The rubber band and its
// spring are those of fingers on a screen (touch.go).
type trackpad struct {
	e *engine
	f *fingers
	// target is the container past an end along axis, 0 across and 1 down.
	target nodeID
	axis   int
	// went is how far the gesture went each way before it kept to one, and
	// lock the axis it keeps to: 0 across, 1 down, both while undecided or
	// going askew.
	went [2]float32
	lock int
	// spent says the momentum is the spring's now: the rest of it scrolls
	// nothing.
	spent bool
	at    time.Time
}

const (
	lockBoth      = -1
	lockUndecided = -2
	// lockAfter is how far fingers go, in DIPs, before they keep to an axis.
	lockAfter = 6
)

// trackpadOnDemand makes the trackpad of a window as its first gesture
// begins, where the system's scroll views have elastic ends (macOS).
var trackpadOnDemand func(e *engine) *trackpad

func newTrackpad(e *engine) *trackpad {
	e.enableTouch()
	f, ok := e.touch.(*fingers)
	if !ok {
		return nil
	}
	return &trackpad{e: e, f: f, lock: lockUndecided}
}

// scroll handles a scroll of a touchpad's gesture, and reports whether
// something took it, and took it sideways.
func (tp *trackpad) scroll(ev *platform.SurfaceEvent) (took, sideways bool) {
	now := tp.e.clock()
	dt := float32(now.Sub(tp.at).Seconds())
	tp.at = now
	dx, dy := float32(ev.DX), float32(ev.DY)
	switch {
	case ev.Momentum:
		if tp.spent {
			return true, false
		}
		if kx, ky := tp.keep(dx, dy); kx != 0 || ky != 0 {
			dx, dy = kx, ky
		}
		if took, sideways = tp.pass(ev, dx, dy); took {
			return took, sideways
		}
		// It reached the end: the spring takes its speed.
		if dt <= 0 || dt > 0.05 {
			dt = 1.0 / 60
		}
		if tp.reach(ev, dx, dy) {
			v := [2]float32{}
			v[tp.axis] = [2]float32{dx, dy}[tp.axis] / dt
			tp.f.startBounce(tp.target, v[0], v[1])
			tp.target, tp.spent = 0, true
			return true, false
		}
		return false, false
	case ev.Phase == platform.ScrollBegan:
		tp.went, tp.lock, tp.spent, tp.target = [2]float32{}, lockUndecided, false, 0
		tp.f.catchBounces()
		if len(tp.f.caught) > 0 {
			// The fingers hold what was springing back where it shows.
			id := tp.f.caught[len(tp.f.caught)-1]
			if o := tp.f.overOf(id); o != nil {
				tp.target, tp.axis = id, 1
				if o.over[0] != 0 {
					tp.axis = 0
				}
			}
			tp.f.caught = tp.f.caught[:0]
		}
	case ev.Phase == platform.ScrollEnded, ev.Phase == platform.ScrollCanceled:
		if tp.target != 0 {
			tp.f.startBounce(tp.target, 0, 0)
			tp.target, tp.spent = 0, true
			return true, false
		}
	}
	if dx == 0 && dy == 0 {
		// What follows gestures hears them begin and end.
		took, sideways = tp.e.scroll(Point{float32(ev.X), float32(ev.Y)}, 0, 0, ev.Precise)
		return took || tp.target != 0, sideways
	}
	dx, dy = tp.keep(dx, dy)
	if tp.target != 0 {
		tp.pull([2]float32{dx, dy}[tp.axis])
		return true, tp.axis == 0
	}
	if took, sideways = tp.pass(ev, dx, dy); took {
		return took, sideways
	}
	if tp.reach(ev, dx, dy) {
		tp.pull([2]float32{dx, dy}[tp.axis])
		return true, tp.axis == 0
	}
	return false, false
}

// keep returns the part of dx, dy along the axis the gesture keeps to, as
// macOS's scroll views do: no fingers go straight.
func (tp *trackpad) keep(dx, dy float32) (float32, float32) {
	if tp.lock == lockUndecided {
		tp.went[0] += abs32(dx)
		tp.went[1] += abs32(dy)
		x, y := tp.went[0], tp.went[1]
		if x+y >= lockAfter {
			switch {
			case x > 2*y:
				tp.lock = 0
			case y > 2*x:
				tp.lock = 1
			default:
				tp.lock = lockBoth
			}
		} else if x > y {
			return dx, 0
		} else {
			return 0, dy
		}
	}
	switch tp.lock {
	case 0:
		return dx, 0
	case 1:
		return 0, dy
	}
	return dx, dy
}

// pass scrolls as the engine does without elastic ends.
func (tp *trackpad) pass(ev *platform.SurfaceEvent, dx, dy float32) (took, sideways bool) {
	if dx == 0 && dy == 0 {
		return true, false
	}
	return tp.e.scroll(Point{float32(ev.X), float32(ev.Y)}, dx, dy, ev.Precise)
}

// reach finds what goes past its end by dx, dy: the innermost container
// under the pointer that scrolls that way.
func (tp *trackpad) reach(ev *platform.SurfaceEvent, dx, dy float32) bool {
	axis, along := 1, panY
	if abs32(dx) > abs32(dy) {
		axis, along = 0, panX
	}
	id, _ := tp.f.panTarget(float32(ev.X), float32(ev.Y), along)
	if id == 0 || !tp.f.canOverscroll(id, axis) {
		return false
	}
	tp.target, tp.axis = id, axis
	return true
}

// pull moves the content past its end by d, or back to it and on.
func (tp *trackpad) pull(d float32) {
	if int(tp.target) >= len(tp.e.nodes) || tp.e.n(tp.target).flags&flagRemoved != 0 {
		tp.target = 0
		return
	}
	tp.f.panAxis(tp.target, tp.axis, d, false)
	if o := tp.f.overOf(tp.target); o == nil || o.raw[tp.axis] == 0 {
		tp.target = 0 // back within its ends
	}
	tp.e.fingersMove = true
	tp.e.wake()
}
