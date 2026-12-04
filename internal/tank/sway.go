package tank

import (
	"image"
	"math"
	"math/rand/v2"
)

// Poses is how many lean poses a swaying plant has, from fully left to fully right.
const Poses = 7

// swayPerPixel is how far a plant's tip moves, per pixel of plant height.
var swayPerPixel = map[string]float64{
	"vallisneria": 0.03, "stem": 0.02, "sword": 0.014, "crypt": 0.012,
	"fern": 0.02, "anubias": 0.008, "bacopa": 0.015, "hairgrass": 0.05,
	"seafan": 0.022, "toadstool": 0.01, "anemone": 0.05, "caulerpa": 0.028,
	"seapen": 0.02, "blackcoral": 0.015, "tubeworms": 0.03,
	"kelp": 0.025, "red algae": 0.028,
}

// lean shifts each row of img sideways by up to amp pixels times bend (−1…1),
// more the higher it sits above the root row, so a plant bends from its base.
func lean(img *image.RGBA, root int, amp, bend float64) *image.RGBA {
	pad := int(math.Ceil(amp))
	b := img.Rect
	out := image.NewRGBA(image.Rect(b.Min.X-pad, b.Min.Y, b.Max.X+pad, b.Max.Y))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		up := min(1, max(0, float64(root-y)/float64(max(root, 1))))
		dx := int(math.Round(amp * math.Pow(up, 1.5) * bend))
		copy(out.Pix[out.PixOffset(b.Min.X+dx, y):], img.Pix[img.PixOffset(b.Min.X, y):img.PixOffset(b.Max.X, y)])
	}
	return out
}

// Pearls returns up to n spots on leaves where oxygen bubbles form.
func (t *Tank) Pearls(r *rand.Rand, n int) [][2]int {
	var leafy []Item
	for _, it := range t.Items {
		if it.Poses != nil && it.Kind != "hairgrass" {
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
