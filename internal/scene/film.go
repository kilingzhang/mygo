package scene

import (
	"image"
	"time"
)

// Film is a part of a window that repeats, as the light running over the
// label of what works, drawn ahead for one period, for a renderer that has
// the system play it: neither the app nor the renderer runs for its frames.
// It holds the finished pixels, what lies under and over what moves
// included, and does not change once a scene holds it.
type Film struct {
	// Rect is the pixels of the window it covers.
	Rect image.Rectangle
	// Pix holds the frames, premultiplied and opaque BGRA, as cells of
	// Rect's size, Columns in a row, in rows without padding.
	Pix             []byte
	Frames, Columns int
	// Period is how long the frames take, each as long as the others. The
	// first begins where the wall clock is at a whole number of periods.
	Period time.Duration
	// Sweeps, when there are any, are played in place of frames: pictures
	// laid over the window one after the other, each seen through a light
	// that goes across them once a period.
	Sweeps []Sweep
	// From and To are where the middle of the light is as a period begins
	// and ends, and Reach how far it goes to either side, in pixels, from
	// Rect's left edge.
	From, To, Reach float32
}

// Sweep is a picture that shows as far as a light on it tells (Film).
type Sweep struct {
	// Pix is the picture, of the film's Rect, as premultiplied BGRA in rows
	// without padding: opaque, or nothing where the light changes nothing.
	Pix []byte
	// Light is how strongly the picture shows, 0 to 255, at points evenly
	// apart from Reach left of the light's middle to Reach right of it.
	Light []byte
}

// Cell returns where frame k is among the pixels of Pix.
func (f *Film) Cell(k int) image.Point {
	return image.Pt(k%f.Columns*f.Rect.Dx(), k/f.Columns*f.Rect.Dy())
}

// Size returns how many pixels wide and high Pix is.
func (f *Film) Size() (w, h int) {
	return f.Columns * f.Rect.Dx(), (f.Frames + f.Columns - 1) / f.Columns * f.Rect.Dy()
}

// At returns f playing over rect, as large as its own, as what it shows moved.
func (f *Film) At(rect image.Rectangle) *Film {
	g := *f
	g.Rect = rect
	return &g
}

// Plays reports whether f plays what g does, perhaps elsewhere (At).
func (f *Film) Plays(g *Film) bool {
	same := f.Rect.Size() == g.Rect.Size() && f.Frames == g.Frames && len(f.Pix) == len(g.Pix) && len(f.Sweeps) == len(g.Sweeps)
	if !same || len(f.Pix) > 0 && &f.Pix[0] != &g.Pix[0] {
		return false
	}
	return len(f.Sweeps) == 0 || &f.Sweeps[0] == &g.Sweeps[0]
}
