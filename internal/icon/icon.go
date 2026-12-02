// Package icon makes Bitquarium's icon, a fish from the fish generator,
// for the tray and for the exe files.
package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/art"
)

// Fish is the icon at 16×16.
func Fish() *image.RGBA { return fish("clownfish", 11) }

// fish draws one species at body length l, centered in 16×16.
func fish(name string, l float64) *image.RGBA {
	var sp *art.Species
	for _, s := range append(art.Freshwater, art.Reef...) {
		if s.Name == name {
			sp = s
		}
	}
	g := art.NewGenome(rand.New(rand.NewPCG(1, 1)), sp)
	g.L, g.H = l, l*sp.Height // small enough that the tail fits in 16 px
	s := g.Frames()[0]
	img := s.Image(color.RGBA{}, 0)
	if img.Rect.Dx() > 16 || img.Rect.Dy() > 16 {
		panic("icon: the fish is bigger than 16 px and would be cut off")
	}
	out := image.NewRGBA(image.Rect(0, 0, 16, 16))
	at := image.Pt((16-img.Rect.Dx())/2, (16-img.Rect.Dy())/2) // center the whole fish, tail and fins included
	draw.Draw(out, img.Rect.Add(at), img, image.Point{}, draw.Over)
	return out
}

// Scale enlarges src k times by whole pixels, keeping them sharp.
func Scale(src *image.RGBA, k int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*k, b.Dy()*k))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			out.SetRGBA(x, y, src.RGBAAt(x/k, y/k))
		}
	}
	return out
}

// ICO wraps the fish at each scale (1 = 16 px) in an .ico file. Windows has
// loaded PNG icon entries since Vista.
func ICO(scales ...int) []byte {
	var head, body bytes.Buffer
	binary.Write(&head, binary.LittleEndian, [3]uint16{0, 1, uint16(len(scales))})
	off := 6 + 16*len(scales)
	fish := Fish()
	for _, k := range scales {
		var p bytes.Buffer
		png.Encode(&p, Scale(fish, k))
		size := uint8(16 * k) // 256 is written as 0
		binary.Write(&head, binary.LittleEndian, struct {
			W, H, Colors, Reserved uint8
			Planes, BPP            uint16
			Size, Offset           uint32
		}{size, size, 0, 0, 1, 32, uint32(p.Len()), uint32(off)})
		off += p.Len()
		body.Write(p.Bytes())
	}
	return append(head.Bytes(), body.Bytes()...)
}
