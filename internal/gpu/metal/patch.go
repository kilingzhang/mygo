//go:build darwin

// Adapted from Alma (https://github.com/yetone/alma).
// Copyright (c) 2025-2026 yetone, MIT License (see LICENSE-alma).

package metal

import (
	"fmt"
	"image"
	"os"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/scene"
)

// A window in which only something small moves, as a spinner while an agent
// works, stops drawing with the GPU. Metal keeps some 120 MB for a process
// for as long as it draws a frame a second, however small the frame, and
// each one presented has the window server compose the whole window again.
//
// So once frames have changed only a little of the window for a while
// (patchAfter), the CPU draws what changes (raster.Patch), into Core
// Animation layers over the Metal layer's, each a patch covering the pixels
// that changed since the last frame drawn with Metal. The Metal layer goes
// on showing that frame around them, and is trimmed as an idle window's. A
// patch holds the pixels of the finished frame, everything over and under
// what moved, so nothing depends on what lies where. The first frame that
// changes more is drawn with Metal, whole, and takes the patches away in
// the same Core Animation transaction.

const (
	// patchAfter is how long frames change only a little of the window
	// before patches show them: past the end of a transition or a scroll,
	// so that only what goes on is drawn so.
	patchAfter = time.Second
	// maxPatches is how many patches there are at most.
	maxPatches = 12
	// A patch drawn on the CPU is to take less than a frame of Metal does.
	// Past patchBudget, averaged over some frames, Metal draws them for
	// patchRest.
	patchBudget = 1500 * time.Microsecond
	patchRest   = 30 * time.Second
)

// noPatches has Metal draw every frame, for measurements that compare.
var noPatches = os.Getenv("MYGO_PATCHES") == "0"

type patches struct {
	// moved is when a frame last changed more than patches show, and rest
	// until when Metal draws every frame.
	moved, rest time.Time
	// host is the layer over the Metal layer that holds the patches, there
	// while any is shown.
	host id
	// rects are the pixels each patch covers, apart from each other, soft
	// what draws them, and layers those that show them.
	rects  []image.Rectangle
	soft   []*raster.Patch
	layers []id
	// next and dirty are scratch space for show.
	next  []image.Rectangle
	dirty []bool
	// took is the CPU time frames take, averaged, and n how many did.
	took time.Duration
	n    int
}

// CGImage and CFData functions, loaded with the first patch.
var cg struct {
	loaded                                                                 bool
	imageCreate, imageRelease, providerCreate, providerRelease, dataCreate uintptr
	clock                                                                  uintptr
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
	c, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_GLOBAL|purego.RTLD_NOW)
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
		{&cg.clock, c, "clock_gettime_nsec_np"}, {&cg.dataCreate, f, "CFDataCreate"},
	} {
		if *s.p, err = purego.Dlsym(s.lib, s.name); err != nil {
			cg.dataCreate = 0
			return false
		}
	}
	return true
}

// threadTime returns the CPU time the thread took so far: on a busy computer
// a patch waits for its turn as a frame of Metal does.
func threadTime() time.Duration {
	const threadCPU = 16 // CLOCK_THREAD_CPUTIME_ID
	t, _, _ := purego.SyscallN(cg.clock, threadCPU)
	return time.Duration(t)
}

// showPatches shows the frame s with patches, unless it is one for Metal:
// it changes too much, or shows what only Metal can. damage is what changed
// since the last frame (r.diff), known unless everything may have.
func (r *Renderer) showPatches(s *scene.Scene, damage []image.Rectangle, known bool) bool {
	p := &r.patches
	if noPatches {
		return false
	}
	now := time.Now()
	// A canvas kept between frames draws from masks the atlas holds for this
	// frame only, so Metal's texture takes them now or never. A transient
	// one is drawn anew in every frame that shows it.
	if !known || keepsCanvas(s) || !r.fitPatches(s, damage) {
		p.moved = now
		return false
	}
	if len(p.rects) == 0 && (now.Sub(p.moved) < patchAfter || now.Before(p.rest) || !loadCG()) {
		return false
	}
	start := threadTime()
	pool(func() {
		inTransaction(func() {
			r.drawPatches(s, damage)
			if r.filmsChange(s) {
				r.playFilms(s)
			}
		})
	})
	r.diff.Remember(s)
	r.redrew = redrewPatches
	p.n++
	p.took += (threadTime() - start - p.took) / time.Duration(min(p.n, 16))
	if p.n >= 16 && p.took > patchBudget {
		// The next frame is Metal's.
		p.rest, p.n, p.took = now.Add(patchRest), 0, 0
	}
	return true
}

// keepsCanvas reports whether s draws a canvas anew that later frames may
// show without drawing it.
func keepsCanvas(s *scene.Scene) bool {
	for _, c := range s.Canvases {
		if !c.Transient {
			return true
		}
	}
	return false
}

// fitPatches sets p.next to the rectangles of the patches that show damage
// and those shown now, and p.dirty to those damage meets, and reports
// whether patches can show them.
func (r *Renderer) fitPatches(s *scene.Scene, damage []image.Rectangle) bool {
	p := &r.patches
	if r.wide || !sceneOpaque(s, hasHoles(s)) || len(damage) > maxPatches || len(p.rects) > 0 && time.Now().Before(p.rest) {
		return false
	}
	p.next = append(p.next[:0], p.rects...)
	for _, d := range damage {
		p.next = joinRect(p.next, d)
	}
	if len(p.next) > maxPatches {
		return false
	}
	bounds, area := r.diff.Bounds(), 0
	p.dirty = p.dirty[:0]
	for i, n := range p.next {
		area += n.Dx() * n.Dy()
		// Merging moves the patches after it to other layers.
		dirty := i >= len(p.rects) || p.rects[i] != n
		for _, d := range damage {
			dirty = dirty || d.Overlaps(n)
		}
		p.dirty = append(p.dirty, dirty)
	}
	if area > raster.MaxPatch {
		return false
	}
	// An effect reading its backdrop draws anew what lies near a change.
	for _, b := range r.diff.BackdropRects(s) {
		for _, n := range p.next {
			if b.Overlaps(n) {
				return false
			}
		}
	}
	for i, n := range p.next {
		if p.dirty[i] && !raster.CanPatch(s, n, bounds) {
			return false
		}
	}
	return true
}

// joinRect adds d to rects, rectangles apart from each other, merging it
// with those it meets.
func joinRect(rects []image.Rectangle, d image.Rectangle) []image.Rectangle {
	for i := 0; i < len(rects); i++ {
		if d.In(rects[i]) {
			return rects
		}
		if d.Overlaps(rects[i]) {
			d = d.Union(rects[i])
			rects = append(rects[:i], rects[i+1:]...)
			i = -1
		}
	}
	return append(rects, d)
}

// drawPatches draws the patches of p.next that p.dirty tells of, what
// damage meets of those shown already and new ones whole, and shows p.next,
// in the transaction around it.
func (r *Renderer) drawPatches(s *scene.Scene, damage []image.Rectangle) {
	p := &r.patches
	if p.host == 0 {
		p.host = r.overlay()
	}
	r.coverLayer(p.host)
	for len(p.layers) < len(p.next) {
		l := send(send(class("CALayer"), "alloc"), "init")
		send(l, "setOpaque:", 1)
		send(p.host, "addSublayer:", l)
		p.layers = append(p.layers, l)
	}
	for len(p.layers) > len(p.next) {
		l := p.layers[len(p.layers)-1]
		p.layers = p.layers[:len(p.layers)-1]
		send(l, "removeFromSuperlayer")
		send(l, "release")
	}
	for i, n := range p.next {
		if !p.dirty[i] {
			continue
		}
		if i >= len(p.soft) {
			p.soft = append(p.soft, new(raster.Patch))
		}
		pix, stride := p.soft[i].Draw(s, n, damage, r.diff.Bounds())
		if len(pix) == 0 {
			continue
		}
		l := p.layers[i]
		if i >= len(p.rects) || p.rects[i] != n {
			msgSetFloat(l, sel("setContentsScale:"), r.scale)
			msgSetRect(l, sel("setFrame:"), r.pointsOf(n))
		}
		img := newCGImage(pix, n.Dx(), n.Dy(), stride)
		send(l, "setContents:", img)
		purego.SyscallN(cg.imageRelease, img)
	}
	p.rects = append(p.rects[:0], p.next...)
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

// presentWithLayers presents drawable, which holds the whole frame s, takes the
// patches away and plays the films of s in the same Core Animation
// transaction.
func (r *Renderer) presentWithLayers(s *scene.Scene, drawable id) {
	inTransaction(func() {
		send(drawable, "present")
		r.dropPatches()
		r.playFilms(s)
	})
}

// dropPatches takes the patches away.
func (r *Renderer) dropPatches() {
	p := &r.patches
	if p.host != 0 {
		inTransaction(func() { send(p.host, "removeFromSuperlayer") })
		for i := range p.layers {
			release(&p.layers[i])
		}
		release(&p.host)
	}
	p.layers, p.rects = p.layers[:0], p.rects[:0]
	for _, s := range p.soft {
		s.Release()
	}
}

// String describes the last frame shown with patches, for FrameInfo.
func (p *patches) String() string {
	area := 0
	for _, r := range p.rects {
		area += r.Dx() * r.Dy()
	}
	return fmt.Sprintf("patched %d areas of %d pixels, %v each", len(p.rects), area, p.took.Round(time.Microsecond))
}
