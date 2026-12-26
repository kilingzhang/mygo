//go:build darwin

package metal

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/scene"
)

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
		r := patchWindow(t, flipped)
		s := patchScene()
		draw(t, r, s, redrewWhole, "the first frame")
		if !r.PlaysFilms() {
			t.Fatal("the window plays no films over an opaque frame")
		}
		f := testFilm(image.Rect(300, 420, 360, 450), 14, 3)
		s.Films = []*scene.Film{f}
		if draw(t, r, s, redrewNothing, "a film starting"); len(r.films.shown) != 1 {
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
		// It goes on over a frame drawn with Metal, and over patches.
		spin(s, 1)
		draw(t, r, s, redrewWhole, "a frame around the film")
		settle(r)
		spin(s, 2)
		if draw(t, r, s, redrewPatches, "a patch beside it"); len(r.films.shown) != 1 || r.films.shown[0].layer != l {
			t.Fatal("the film did not go on")
		}
		s.Films = nil
		if draw(t, r, s, redrewNothing, "the film over"); len(r.films.shown) != 0 || r.films.host != 0 {
			t.Fatal("the film still plays")
		}
	}
}

// A light shows its picture as strongly as it is there, where it is, and nothing
// of it where the picture has nothing.
func TestSweepsShowTheirLight(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		r := patchWindow(t, flipped)
		s := patchScene()
		draw(t, r, s, redrewWhole, "the first frame")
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
		if draw(t, r, s, redrewNothing, "a light starting"); len(r.films.shown) != 1 {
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
		if draw(t, r, s, redrewNothing, "the light over"); r.films.host != 0 {
			t.Fatal("the light still plays")
		}
	}
}
