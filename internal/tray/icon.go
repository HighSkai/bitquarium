package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// fishIcon draws a 16×16 orange fish facing right with bitsai's tools.
// shortcut: a fixed fish until the fish generator exists (milestone 3), then the icon should come from it.
func fishIcon() *image.RGBA {
	c := canvas.New(16, 16)
	orange, fin := palette.ID("orange"), palette.ID("persimmon")
	canvas.Tube(c, canvas.Spline([]canvas.P{{X: 4.5, Y: 8, R: 1.3}, {X: 7.5, Y: 8, R: 3.3}, {X: 10.5, Y: 8, R: 3.2}, {X: 13.5, Y: 8, R: 1.6}}, 0.5), orange, 2)
	canvas.Tube(c, []canvas.P{{X: 5, Y: 8, R: 1.2}, {X: 1.7, Y: 4.8, R: 1.4}}, fin, 1)  // tail, top lobe
	canvas.Tube(c, []canvas.P{{X: 5, Y: 8, R: 1.2}, {X: 1.7, Y: 11.2, R: 1.4}}, fin, 1) // tail, bottom lobe
	canvas.Tube(c, []canvas.P{{X: 7.5, Y: 5, R: 1}, {X: 10, Y: 3.8, R: 0.6}}, fin, 1)   // dorsal fin
	canvas.Outline(c)
	c.Restyle(12, 7, palette.Outline) // eye
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for i, px := range c.Px {
		img.SetRGBA(i%c.W, i/c.W, px)
	}
	return img
}

// icon returns the tray icon at 16 px and, scaled up by whole pixels, at 32 px for high-DPI screens.
func icon() []byte { return ico(fishIcon(), scale(fishIcon(), 2)) }

func scale(src *image.RGBA, k int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*k, b.Dy()*k))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			out.SetRGBA(x, y, src.RGBAAt(x/k, y/k))
		}
	}
	return out
}

// ico wraps PNGs in an .ico container; Windows has loaded PNG icon entries since Vista.
func ico(imgs ...image.Image) []byte {
	var head, body bytes.Buffer
	binary.Write(&head, binary.LittleEndian, [3]uint16{0, 1, uint16(len(imgs))})
	off := 6 + 16*len(imgs)
	for _, img := range imgs {
		var p bytes.Buffer
		png.Encode(&p, img)
		b := img.Bounds()
		binary.Write(&head, binary.LittleEndian, struct {
			W, H, Colors, Reserved uint8
			Planes, BPP            uint16
			Size, Offset           uint32
		}{uint8(b.Dx()), uint8(b.Dy()), 0, 0, 1, 32, uint32(p.Len()), uint32(off)})
		off += p.Len()
		body.Write(p.Bytes())
	}
	return append(head.Bytes(), body.Bytes()...)
}
