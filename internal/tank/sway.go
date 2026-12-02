package tank

import (
	"image"
	"image/draw"
	"math"
	"math/rand/v2"
)

// SwayFrames is how many frames one sway cycle of the plants takes.
const SwayFrames = 8

// swayPerPixel is how far a plant's tip moves, per pixel of plant height.
var swayPerPixel = map[string]float64{
	"vallisneria": 0.025, "stem": 0.018, "sword": 0.012, "crypt": 0.01,
	"fern": 0.02, "anubias": 0.006,
	"seafan": 0.02, "toadstool": 0.008, "anemone": 0.05, "caulerpa": 0.025,
}

// LayerFrames draws the scenery's three depth bands (back on the water,
// middle, front) once per sway frame. Each plant's phase follows its place in
// the world, so the sway rolls across the tank like a gentle current. A band
// where nothing sways repeats one image in every frame.
func (t *Tank) LayerFrames() [3][]*image.RGBA {
	var out [3][]*image.RGBA
	var sways [3]bool
	for _, it := range t.Items {
		sways[layerOf(it.Z)] = sways[layerOf(it.Z)] || it.Sway >= 0.5
	}
	for l := range out {
		for f := range SwayFrames {
			if f > 0 && !sways[l] {
				out[l] = append(out[l], out[l][0])
				continue
			}
			img := image.NewRGBA(t.Water.Rect)
			if l == 0 {
				draw.Draw(img, img.Rect, t.Water, image.Point{}, draw.Src)
			}
			out[l] = append(out[l], img)
		}
	}
	for _, it := range t.Items {
		l := layerOf(it.Z)
		if it.Sway < 0.5 {
			for f, dst := range out[l] {
				if f == 0 || sways[l] {
					draw.Draw(dst, it.Img.Rect.Add(image.Pt(it.X, it.Y)), it.Img, image.Point{}, draw.Over)
				}
			}
			continue
		}
		phase := float64(t.X+it.RootX) / 45
		for f, dst := range out[l] {
			s := sway(it.Img, it.RootY-it.Y, it.Sway, 2*math.Pi*float64(f)/SwayFrames+phase)
			draw.Draw(dst, s.Rect.Add(image.Pt(it.X, it.Y)), s, s.Rect.Min, draw.Over)
		}
	}
	return out
}

func layerOf(z float64) int {
	switch {
	case z >= 0.7:
		return 2
	case z >= 0.3:
		return 1
	}
	return 0
}

// sway shifts each row of img sideways, more the higher it sits above the
// root row, so a plant bends from its base.
func sway(img *image.RGBA, root int, amp, phase float64) *image.RGBA {
	pad := int(math.Ceil(amp))
	b := img.Rect
	out := image.NewRGBA(image.Rect(b.Min.X-pad, b.Min.Y, b.Max.X+pad, b.Max.Y))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		up := min(1, max(0, float64(root-y)/float64(max(root, 1))))
		dx := int(math.Round(amp * math.Pow(up, 1.5) * math.Sin(phase)))
		copy(out.Pix[out.PixOffset(b.Min.X+dx, y):], img.Pix[img.PixOffset(b.Min.X, y):img.PixOffset(b.Max.X, y)])
	}
	return out
}

// Pearls returns up to n spots on leaves where oxygen bubbles form.
func (t *Tank) Pearls(r *rand.Rand, n int) [][2]int {
	var leafy []Item
	for _, it := range t.Items {
		if swayPerPixel[it.Kind] > 0 && it.Kind != "hairgrass" {
			leafy = append(leafy, it)
		}
	}
	var out [][2]int
	for tries := 0; len(leafy) > 0 && len(out) < n && tries < n*30; tries++ {
		it := leafy[r.IntN(len(leafy))]
		x, y := r.IntN(it.Img.Rect.Dx()), r.IntN(max(1, it.Img.Rect.Dy()*2/3))
		if it.Img.RGBAAt(x, y).A == 255 {
			out = append(out, [2]int{it.X + x, it.Y + y})
		}
	}
	return out
}
