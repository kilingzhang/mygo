//go:build darwin

// Adapted from Alma (https://github.com/yetone/alma).
// Copyright (c) 2025-2026 yetone, MIT License (see LICENSE-alma).

package metal

import (
	"image"
	"os"
	"runtime"
	"slices"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/scene"
)

// What repeats in a window (scene.Film) is played by Core Animation, in
// layers over the frames drawn: the image of a layer holds
// all of the film's frames, and an animation without end moves the part of it
// that shows. The render server runs it, at the film's rate, as it runs an
// app's other animations: the app sleeps, and gives it nothing to upload.
// A light running over a drawing (scene.Sweep) is a picture of the drawing lit,
// behind a mask that is as strong as the light, which an animation moves.
// Films come and go in the Core Animation transaction of the frame that
// has them or no longer does.

type films struct {
	// host is the layer over the Metal layer that holds the films, there
	// while any plays.
	host  id
	shown []filmLayer
}

type filmLayer struct {
	film  *scene.Film
	layer id
}

// caFrameRateRange mirrors Core Animation's CAFrameRateRange.
type caFrameRateRange struct{ Minimum, Maximum, Preferred float32 }

var filmMsg struct {
	rate   func(obj id, sel uintptr, r caFrameRateRange)
	rect   func(obj id, sel uintptr, r cgRect) id
	number func(obj id, sel uintptr, v float64) id
}

// noFilms has every frame of what repeats drawn, for measurements that compare.
var noFilms = os.Getenv("MYGO_FILMS") == "0"

// PlaysFilms reports whether films can play over the frames drawn, whose
// colors theirs are.
func (r *Renderer) PlaysFilms() bool {
	return runtime.GOOS != "ios" && !noFilms && !r.wide && r.layer != 0 && loadCG()
}

// filmsChange reports whether s plays other films than those shown.
func (r *Renderer) filmsChange(s *scene.Scene) bool {
	return !slices.EqualFunc(r.films.shown, s.Films, func(l filmLayer, f *scene.Film) bool { return l.film == f })
}

// playFilms shows the films of s, in the transaction of its frame.
func (r *Renderer) playFilms(s *scene.Scene) {
	fs := &r.films
	fs.shown = slices.DeleteFunc(fs.shown, func(l filmLayer) bool {
		if slices.ContainsFunc(s.Films, l.film.Plays) {
			return false
		}
		send(l.layer, "removeFromSuperlayer")
		release(&l.layer)
		return true
	})
	if len(s.Films) == 0 {
		if fs.host != 0 {
			send(fs.host, "removeFromSuperlayer")
			release(&fs.host)
		}
		return
	}
	if fs.host == 0 {
		fs.host = r.overlay()
	}
	r.coverLayer(fs.host)
	for i, f := range s.Films {
		k := slices.IndexFunc(fs.shown, func(l filmLayer) bool { return l.film.Plays(f) })
		if k < 0 {
			fs.shown = slices.Insert(fs.shown, i, filmLayer{f, r.filmLayer(f)})
			continue
		}
		l := fs.shown[k]
		if l.film.Rect != f.Rect {
			msgSetRect(l.layer, sel("setFrame:"), r.pointsOf(f.Rect))
		}
		fs.shown = slices.Insert(slices.Delete(fs.shown, k, k+1), i, filmLayer{f, l.layer})
	}
}

// filmLayer returns a new layer playing f, in the films' host.
func (r *Renderer) filmLayer(f *scene.Film) id {
	if filmMsg.rate == nil {
		purego.RegisterFunc(&filmMsg.rate, msgSend)
		purego.RegisterFunc(&filmMsg.rect, msgSend)
		purego.RegisterFunc(&filmMsg.number, msgSend)
	}
	if len(f.Sweeps) > 0 {
		return r.sweepLayer(f)
	}
	w, h := f.Size()
	l := send(send(class("CALayer"), "alloc"), "init")
	send(l, "setOpaque:", 1)
	msgSetFloat(l, sel("setContentsScale:"), r.scale)
	nearest := nsString("nearest")
	send(l, "setMagnificationFilter:", nearest)
	send(l, "setMinificationFilter:", nearest)
	msgSetRect(l, sel("setFrame:"), r.pointsOf(f.Rect))
	img := newCGImage(f.Pix, w, h, 4*w)
	send(l, "setContents:", img)
	purego.SyscallN(cg.imageRelease, img)

	cells := make([]id, f.Frames)
	for k := range cells {
		at := f.Cell(k)
		cell := cgRect{float64(at.X) / float64(w), float64(at.Y) / float64(h), float64(f.Rect.Dx()) / float64(w), float64(f.Rect.Dy()) / float64(h)}
		if k == 0 {
			msgSetRect(l, sel("setContentsRect:"), cell)
		}
		cells[k] = filmMsg.rect(class("NSValue"), uintptr(sel("valueWithRect:")), cell)
	}
	a := send(class("CAKeyframeAnimation"), "animationWithKeyPath:", nsString("contentsRect"))
	send(a, "setValues:", send(class("NSArray"), "arrayWithObjects:count:", uintptr(unsafe.Pointer(&cells[0])), uintptr(len(cells))))
	send(a, "setCalculationMode:", nsString("discrete"))
	play(l, a, f, float32(float64(f.Frames)/f.Period.Seconds()))
	send(r.films.host, "addSublayer:", l)
	return l
}

// play has a, an animation of a period of f, go on without end on l, where the
// clock is in the period.
func play(l, a id, f *scene.Film, fps float32) {
	msgSetFloat(a, sel("setDuration:"), f.Period.Seconds())
	msgSetFloat(a, sel("setRepeatDuration:"), 1e9)
	msgSetFloat(a, sel("setTimeOffset:"), time.Duration(time.Now().UnixNano()%int64(f.Period)).Seconds())
	filmMsg.rate(a, uintptr(sel("setPreferredFrameRateRange:")), caFrameRateRange{fps, fps, fps})
	send(l, "addAnimation:forKey:", a, nsString("film"))
}

// sweepLayer returns a new layer with the lights of f, in the films' host.
func (r *Renderer) sweepLayer(f *scene.Film) id {
	group := send(send(class("CALayer"), "alloc"), "init")
	msgSetRect(group, sel("setFrame:"), r.pointsOf(f.Rect))
	send(group, "setMasksToBounds:", 1)
	w, h := float64(f.Rect.Dx())/r.scale, float64(f.Rect.Dy())/r.scale
	at := func(x float32) id {
		return filmMsg.number(class("NSNumber"), uintptr(sel("numberWithDouble:")), float64(x)/r.scale)
	}
	for _, s := range f.Sweeps {
		l := send(send(class("CALayer"), "alloc"), "init")
		msgSetFloat(l, sel("setContentsScale:"), r.scale)
		msgSetRect(l, sel("setFrame:"), cgRect{0, 0, w, h})
		img := newCGImageAlpha(s.Pix, f.Rect.Dx(), f.Rect.Dy())
		send(l, "setContents:", img)
		purego.SyscallN(cg.imageRelease, img)

		light := make([]byte, 4*len(s.Light))
		for i, v := range s.Light {
			light[4*i], light[4*i+1], light[4*i+2], light[4*i+3] = v, v, v, v
		}
		mask := send(send(class("CALayer"), "alloc"), "init")
		// The first and last points stand in the middle of the first and last
		// pixel of its image.
		n := float64(len(s.Light))
		reach := float64(f.Reach) / r.scale * n / max(1, n-1)
		msgSetRect(mask, sel("setFrame:"), cgRect{float64(f.From)/r.scale - reach, 0, 2 * reach, h})
		img = newCGImageAlpha(light, len(s.Light), 1)
		send(mask, "setContents:", img)
		purego.SyscallN(cg.imageRelease, img)
		a := send(class("CABasicAnimation"), "animationWithKeyPath:", nsString("position.x"))
		send(a, "setFromValue:", at(f.From))
		send(a, "setToValue:", at(f.To))
		play(mask, a, f, sweepRate)
		send(l, "setMask:", mask)
		release(&mask)
		send(group, "addSublayer:", l)
		release(&l)
	}
	send(r.films.host, "addSublayer:", group)
	return group
}

// sweepRate is how many times a second a light moves.
const sweepRate = 60

// CGImage and CFData functions, loaded with the first film.
var cg struct {
	loaded                                                                 bool
	imageCreate, imageRelease, providerCreate, providerRelease, dataCreate uintptr
}

func loadCG() bool {
	if cg.loaded {
		return cg.dataCreate != 0
	}
	cg.loaded = true
	g, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return false
	}
	f, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return false
	}
	for _, s := range []struct {
		p    *uintptr
		lib  uintptr
		name string
	}{
		{&cg.imageCreate, g, "CGImageCreate"}, {&cg.imageRelease, g, "CGImageRelease"},
		{&cg.providerCreate, g, "CGDataProviderCreateWithCFData"}, {&cg.providerRelease, g, "CGDataProviderRelease"},
		{&cg.dataCreate, f, "CFDataCreate"},
	} {
		if *s.p, err = purego.Dlsym(s.lib, s.name); err != nil {
			cg.dataCreate = 0
			return false
		}
	}
	return true
}

// overlay returns a new layer over the Metal layer's frame, for layers placed
// from the top left, as the frame's pixels: flipped, unless a layer around
// the Metal layer is.
func (r *Renderer) overlay() id {
	l := send(send(class("CALayer"), "alloc"), "init")
	if byte(send(r.layer, "contentsAreFlipped")) == 0 {
		send(l, "setGeometryFlipped:", 1)
	}
	send(r.layer, "addSublayer:", l)
	return l
}

// coverLayer has l, an overlay, cover the Metal layer.
func (r *Renderer) coverLayer(l id) {
	msgSetRect(l, sel("setFrame:"), cgRect{0, 0, float64(r.w) / r.scale, float64(r.h) / r.scale})
}

// pointsOf returns the pixels n of the frame in points.
func (r *Renderer) pointsOf(n image.Rectangle) cgRect {
	return cgRect{
		float64(n.Min.X) / r.scale, float64(n.Min.Y) / r.scale,
		float64(n.Dx()) / r.scale, float64(n.Dy()) / r.scale,
	}
}

// newCGImage returns a CGImage of a copy of pix, w×h opaque BGRA pixels in rows
// of stride bytes, for the caller to release.
func newCGImage(pix []byte, w, h, stride int) id {
	return newCGImageOf(pix, w, h, stride, 6) // no alpha, first
}

// newCGImageAlpha returns a CGImage of a copy of pix, w×h premultiplied BGRA
// pixels in rows without padding, for the caller to release.
func newCGImageAlpha(pix []byte, w, h int) id {
	return newCGImageOf(pix, w, h, 4*w, 2) // premultiplied alpha, first
}

func newCGImageOf(pix []byte, w, h, stride int, alpha uintptr) id {
	data, _, _ := purego.SyscallN(cg.dataCreate, 0, uintptr(unsafe.Pointer(&pix[0])), uintptr(len(pix)))
	provider, _, _ := purego.SyscallN(cg.providerCreate, data)
	info := alpha | 2<<12 // 32 bits, little endian
	img, _, _ := purego.SyscallN(cg.imageCreate, uintptr(w), uintptr(h), 8, 32, uintptr(stride), srgb, info, provider, 0, 0, 0)
	purego.SyscallN(cg.providerRelease, provider)
	purego.SyscallN(cfRelease, data)
	return img
}

// inTransaction runs fn, whose changes to layers show at once, together.
func inTransaction(fn func()) {
	tx := class("CATransaction")
	send(tx, "begin")
	send(tx, "setDisableActions:", 1)
	fn()
	send(tx, "commit")
}
