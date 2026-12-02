package scene

import (
	"image"
	"image/color"

	"github.com/HighSkai/bitquarium/internal/palette"
)

// bayer is the 4×4 ordered-dither matrix: instead of blending, neighboring
// ramp colors cross-hatch, the way 16-bit consoles drew gradients.
var bayer = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

// water fills w×h with the ramp from light at the surface to deep at the floor:
// flat bands of each color with a dithered seam between them.
func water(w, h int, r *palette.Ramp) *image.RGBA {
	stops := []color.RGBA{r[palette.Light], r[palette.Base], r[palette.Shade], r[palette.Deep]}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		pos := float64(y) / float64(max(h-1, 1)) * float64(len(stops)-1)
		i := min(int(pos), len(stops)-2)
		mix := min(1, max(0, (pos-float64(i)-0.5)*2+0.5)) // the middle half of each band dithers, the rest is flat
		for x := range w {
			c := stops[i]
			if mix > (bayer[y%4][x%4]+0.5)/16 {
				c = stops[i+1]
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}
