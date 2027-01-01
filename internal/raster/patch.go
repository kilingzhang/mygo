// Adapted from Alma (https://github.com/yetone/alma).
// Copyright (c) 2025-2026 yetone, MIT License (see LICENSE-alma).

package raster

import (
	"image"

	"github.com/egoist/mygo/internal/scene"
)

// MaxPatch is the most pixels a Patch draws at once: what one core draws
// without waking others (workArea).
const MaxPatch = workArea

// Patch draws a small part of scenes, one after the other, into memory of
// about its size, for what shows it over the frame a GPU drew (ui's films).
type Patch struct {
	d    drawer
	mem  *pixels
	img  Image
	area image.Rectangle
}

// CanPatch reports whether the pixels of s within area can be drawn on
// their own at about the cost of their size, bounds being where each
// operation of s draws (scene.Differ.Bounds). They cannot where an
// operation reads more than it draws there, or what only a GPU has: an
// effect, an image blurred the whole of it, one whose owner dropped the
// pixels its file, and a canvas (scene.NewCanvas) all it shows.
func CanPatch(s *scene.Scene, area image.Rectangle, bounds []image.Rectangle) bool {
	if area.Dx()*area.Dy() > MaxPatch || len(bounds) < len(s.Ops) {
		return false
	}
	for i := range s.Ops {
		op := &s.Ops[i]
		if !bounds[i].Overlaps(area) {
			continue
		}
		if op.Kind == scene.OpHole || op.Kind == scene.OpEffect || op.Kind == scene.OpImage && op.Blur != 0 || !hasPixels(s.ImageOf(op)) {
			return false
		}
	}
	return true
}

func hasPixels(img *scene.Image) bool {
	return img == nil || len(img.Pix) >= 4*img.W*img.H && (img.Scene == nil || img.PixVersion == img.Version())
}

// Draw draws the pixels of s within area, for which CanPatch holds, and
// returns them, as premultiplied BGRA, area.Dy() rows of stride bytes,
// valid until the next Draw.
func (p *Patch) Draw(s *scene.Scene, area image.Rectangle, bounds []image.Rectangle) (pix []byte, stride int) {
	area = area.Intersect(image.Rect(0, 0, s.Width, s.Height))
	if area.Empty() {
		return nil, 0
	}
	// The renderers address the pixels of a whole frame. This one's rows
	// are only as long as area's, one after the other, so that area's
	// pixels lie together at the end of memory whose rest is never touched,
	// and takes none.
	stride = 4 * area.Dx()
	at := area.Min.Y*stride + 4*area.Min.X
	if area != p.area || s.Width != p.img.W || s.Height != p.img.H {
		n := at + area.Dy()*stride + 4*s.Width
		p.mem.free()
		p.mem, p.area = allocPixels(n), area
		p.img = Image{W: s.Width, H: s.Height, Stride: stride, Pix: p.mem.b[:n]}
	}
	p.d.draw(&p.img, s, area, bounds)
	return p.img.Pix[at : at+area.Dy()*stride], stride
}

// Release frees what Draw keeps.
func (p *Patch) Release() {
	p.mem.free()
	*p = Patch{}
}
