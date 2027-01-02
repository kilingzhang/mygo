//go:build darwin

// Adapted from Alma (https://github.com/yetone/alma).
// Copyright (c) 2025-2026 yetone, MIT License (see LICENSE-alma).

package metal

import (
	"image"
	"math"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/scene"
)

func filmWindow(t *testing.T, flipped bool) *Renderer {
	t.Helper()
	if err := load(); err != nil {
		t.Skipf("no Metal device: %v", err)
	}
	var root id
	pool(func() {
		root = send(send(class("CALayer"), "alloc"), "init")
		msgSetRect(root, sel("setFrame:"), cgRect{0, 0, 450, 350})
		if flipped {
			send(root, "setGeometryFlipped:", 1)
		}
	})
	r, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		r.Release()
		release(&root)
	})
	return r
}

func filmScene() *scene.Scene {
	s := gputest.OpaqueScene(900, 700)
	s.Scale = 2
	s.Background = scene.Color{R: 30, G: 34, B: 40, A: 255}
	return s
}

// spin changes the small box at the end of the scene, step by step.
func spin(s *scene.Scene, step int) {
	op := &s.Ops[len(s.Ops)-1]
	op.Rect = scene.Rect{X: 300 + float32(step%7), Y: 250, W: 40, H: 30}
	op.Color.R = byte(10 + 31*step)
}

func draw(t *testing.T, r *Renderer, s *scene.Scene, nothing bool, what string) {
	t.Helper()
	if err := r.Render(s); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	// A frame waiting for its drawable is drawn once that comes, by the
	// main thread, which a test does not run.
	if r.pre.wait(); r.pending.cb != 0 {
		pool(func() { r.finishPending(true) })
	}
	if got := r.redrew == redrewNothing; got != nothing {
		t.Fatalf("%s: drawn as %d (%s)", what, r.redrew, r.FrameInfo())
	}
}

// layerPixels draws layer and those in it as Core Animation shows them, but
// for what Metal draws, in w×h pixels.
func layerPixels(t *testing.T, layer id, w, h int, scale float64) []byte {
	t.Helper()
	g, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		t.Fatal(err)
	}
	var create func(data unsafe.Pointer, w, h, bits, stride, space uintptr, info uint32) uintptr
	var scaleCTM, translate func(ctx uintptr, x, y float64)
	var free func(ctx uintptr)
	purego.RegisterLibFunc(&create, g, "CGBitmapContextCreate")
	purego.RegisterLibFunc(&scaleCTM, g, "CGContextScaleCTM")
	purego.RegisterLibFunc(&translate, g, "CGContextTranslateCTM")
	purego.RegisterLibFunc(&free, g, "CGContextRelease")
	pix := make([]byte, 4*w*h)
	ctx := create(unsafe.Pointer(&pix[0]), uintptr(w), uintptr(h), 8, uintptr(4*w), srgb, 2|2<<12)
	if ctx == 0 {
		t.Fatal("no bitmap context")
	}
	defer free(ctx)
	pool(func() {
		if byte(send(layer, "contentsAreFlipped")) != 0 {
			// It draws in its own geometry, from the top down.
			translate(ctx, 0, float64(h))
			scaleCTM(ctx, 1, -1)
		}
	})
	scaleCTM(ctx, scale, scale)
	pool(func() { send(layer, "renderInContext:", ctx) })
	return pix
}

// testFilm is a film of n frames over rect, each pixel telling its frame and
// where in it that is.
func testFilm(rect image.Rectangle, n, columns int) *scene.Film {
	f := &scene.Film{Rect: rect, Frames: n, Columns: columns, Period: time.Second}
	w, h := f.Size()
	f.Pix = make([]byte, 4*w*h)
	for k := range n {
		o := f.Cell(k)
		for y := range rect.Dy() {
			for x := range rect.Dx() {
				copy(f.Pix[4*((o.Y+y)*w+o.X+x):], []byte{byte(40 + 9*k), byte(5 * y), byte(3 * x), 255})
			}
		}
	}
	return f
}

// Core Animation shows the frame of a film that its layer points at, the
// right way up, over the pixels it stands for, and none once a frame has no
// film.
func TestFilmsShowTheirFrames(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		r := filmWindow(t, flipped)
		s := filmScene()
		draw(t, r, s, false, "the first frame")
		if !r.PlaysFilms() {
			t.Fatal("the window plays no films over an opaque frame")
		}
		f := testFilm(image.Rect(300, 420, 360, 450), 14, 3)
		s.Films = []*scene.Film{f}
		if draw(t, r, s, true, "a film starting"); len(r.films.shown) != 1 {
			t.Fatalf("%d films play, not 1", len(r.films.shown))
		}
		l := r.films.shown[0].layer
		if n := int(send(send(l, "animationKeys"), "count")); n != 1 {
			t.Fatalf("the layer has %d animations, not 1", n)
		}
		w, h := f.Size()
		for _, k := range []int{0, 5, 13} {
			o := f.Cell(k)
			msgSetRect(l, sel("setContentsRect:"), cgRect{float64(o.X) / float64(w), float64(o.Y) / float64(h), 60 / float64(w), 30 / float64(h)})
			got := layerPixels(t, r.superlayer, s.Width, s.Height, r.scale)
			off, stray := 0, 0
			for y := range s.Height {
				for x := range s.Width {
					p := got[4*(y*s.Width+x):][:4]
					if at := image.Pt(x, y); !at.In(f.Rect) {
						if p[3] != 0 {
							stray++
						}
						continue
					}
					want := [4]byte{byte(40 + 9*k), byte(5 * (y - f.Rect.Min.Y)), byte(3 * (x - f.Rect.Min.X)), 255}
					for c := range 4 {
						if d := int(p[c]) - int(want[c]); d < -2 || d > 2 {
							off++
							break
						}
					}
				}
			}
			if off > 0 || stray > 0 {
				t.Errorf("flipped %v, frame %d: %d pixels are wrong, and %d are drawn beside it", flipped, k, off, stray)
			}
		}
		// It goes on over the next frames, also where it moves.
		spin(s, 1)
		draw(t, r, s, false, "a frame around the film")
		spin(s, 2)
		s.Films = []*scene.Film{f.At(f.Rect.Add(image.Pt(0, -20)))}
		if draw(t, r, s, false, "a frame moving it"); len(r.films.shown) != 1 || r.films.shown[0].layer != l {
			t.Fatal("the film did not go on")
		}
		if got := msgRect(l, sel("frame")); got != r.pointsOf(s.Films[0].Rect) {
			t.Fatalf("the film moved to %v", got)
		}
		s.Films = nil
		if draw(t, r, s, true, "the film over"); len(r.films.shown) != 0 || r.films.host != 0 {
			t.Fatal("the film still plays")
		}
	}
}

// A light shows its picture as strongly as it is there, where it is, and nothing
// of it where the picture has nothing.
func TestSweepsShowTheirLight(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		r := filmWindow(t, flipped)
		s := filmScene()
		draw(t, r, s, false, "the first frame")
		rect := image.Rect(300, 420, 400, 450)
		f := &scene.Film{Rect: rect, Period: time.Second, From: -20, To: 120, Reach: 20}
		pix := make([]byte, 4*rect.Dx()*rect.Dy())
		for y := range rect.Dy() / 2 { // the upper half only
			for x := range rect.Dx() {
				copy(pix[4*(y*rect.Dx()+x):], []byte{40, 80, 200, 255})
			}
		}
		light := make([]byte, 41) // a tent, up to 200
		for i := range light {
			light[i] = byte(10 * min(i, 40-i))
		}
		f.Sweeps = []scene.Sweep{{Pix: pix, Light: light}}
		s.Films = []*scene.Film{f}
		if draw(t, r, s, true, "a light starting"); len(r.films.shown) != 1 {
			t.Fatalf("%d films play, not 1", len(r.films.shown))
		}
		l := send(send(send(r.films.shown[0].layer, "sublayers"), "firstObject"), "mask")
		if n := int(send(send(l, "animationKeys"), "count")); n != 1 {
			t.Fatalf("the light has %d animations, not 1", n)
		}
		for _, middle := range []int{0, 50, 90} {
			box := msgRect(l, sel("frame"))
			box.X = float64(middle)/r.scale - box.W/2
			msgSetRect(l, sel("setFrame:"), box)
			got := layerPixels(t, r.superlayer, s.Width, s.Height, r.scale)
			off := 0
			for y := rect.Min.Y - 5; y < rect.Max.Y+5; y++ {
				for x := rect.Min.X - 10; x < rect.Max.X+10; x++ {
					a := 0.0
					if at := image.Pt(x, y); at.In(rect) && y < rect.Min.Y+rect.Dy()/2 {
						a = max(0, 200-10*math.Abs(float64(x-rect.Min.X)+0.5-float64(middle))) / 255
					}
					p := got[4*(y*s.Width+x):][:4]
					for c, v := range []float64{40, 80, 200, 255} {
						if math.Abs(float64(p[c])-a*v) > 8 {
							off++
							break
						}
					}
				}
			}
			if off > 0 {
				t.Errorf("flipped %v, the light at %d: %d pixels are wrong", flipped, middle, off)
			}
		}
		s.Films = nil
		if draw(t, r, s, true, "the light over"); r.films.host != 0 {
			t.Fatal("the light still plays")
		}
	}
}

// The films of zoomed content lie over the pixels they stand for: the layer's
// scale is the screen's, whatever the zoom.
func TestFilmsOfZoomedContentLieOverTheirPixels(t *testing.T) {
	r := filmWindow(t, false)
	s := filmScene()
	s.Scale, s.Zoom = 2*1.05, 1.05
	draw(t, r, s, false, "the first frame")
	if !r.PlaysFilms() {
		t.Fatal("the window plays no films")
	}
	s.Films = []*scene.Film{testFilm(image.Rect(300, 420, 360, 450), 14, 3)}
	draw(t, r, s, true, "a film starting")
	got, want := msgRect(r.films.shown[0].layer, sel("frame")), cgRect{150, 210, 30, 15}
	for _, d := range []float64{got.X - want.X, got.Y - want.Y, got.W - want.W, got.H - want.H} {
		if math.Abs(d) > .01 {
			t.Fatalf("the film lies at %v, want %v", got, want)
		}
	}
}
