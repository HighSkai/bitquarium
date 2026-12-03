// Package art draws every sprite in the tank from a random source, with
// bitsai's ramps, tubes and cleanup passes. Nothing is loaded from files.
package art

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Sprite is a cropped drawing plus the point where it meets the sand (or the
// rock or wood it grows on) and the points other parts may grow from.
type Sprite struct {
	C            *canvas.Canvas
	RootX, RootY int      // in C's pixels
	Attach       [][2]int // in C's pixels: ledges and forks for plants that grow on hardscape
}

// finish runs the cleanup passes and crops, keeping root and attach points in place.
func finish(c *canvas.Canvas, rx, ry float64, attach [][2]int, outline bool) Sprite {
	canvas.Despeckle(c)
	if outline {
		canvas.Outline(c)
	}
	out, x0, y0 := c.Crop()
	for i := range attach {
		attach[i][0] -= x0
		attach[i][1] -= y0
	}
	return Sprite{C: out, RootX: int(rx) - x0, RootY: int(ry) - y0, Attach: attach}
}

// Image converts the sprite to pixels, mixed toward fog by amount (0 = none),
// the way things fade with distance underwater.
func (s Sprite) Image(fog color.RGBA, amount float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, s.C.W, s.C.H))
	for i, px := range s.C.Px {
		if px.A == 0 {
			continue
		}
		k, amount := float64(px.A)/255, amount // image.RGBA wants color premultiplied by alpha
		if palette.Glow(s.C.Mat[i]) {
			amount = 0 // living light shines through the murk
		}
		mix := func(a, b uint8) uint8 { return uint8(math.Round((float64(a) + (float64(b)-float64(a))*amount) * k)) }
		img.SetRGBA(i%s.C.W, i/s.C.W, color.RGBA{mix(px.R, fog.R), mix(px.G, fog.G), mix(px.B, fog.B), px.A})
	}
	return img
}

// path walks length pixels from (x, y) starting at angle a (0 is straight up,
// positive leans right) and turning by bend radians along the way.
func path(x, y, a, length, bend float64) []canvas.P {
	n := max(3, int(length/1.5))
	pts := make([]canvas.P, 0, n+1)
	step := length / float64(n)
	for i := 0; i <= n; i++ {
		pts = append(pts, canvas.P{X: x, Y: y})
		ang := a + bend*float64(i)/float64(n)
		x += math.Sin(ang) * step
		y -= math.Cos(ang) * step
	}
	return pts
}

// leaf draws a blade along path(...) whose radius at t∈[0,1] is width(t), and returns its centerline.
func leaf(c *canvas.Canvas, x, y, a, length, bend float64, width func(t float64) float64, mat uint8, depth int8) []canvas.P {
	pts := path(x, y, a, length, bend)
	for i := range pts {
		pts[i].R = max(0.55, width(float64(i)/float64(len(pts)-1))) // under ~0.5 px a stroke breaks into dots
	}
	canvas.Tube(c, pts, mat, depth)
	return pts
}

// Width profiles.
func ribbon(w float64) func(float64) float64 {
	return func(t float64) float64 { return w * min(1, (1-t)*5) }
}
func lance(w float64) func(float64) float64 {
	return func(t float64) float64 { return w * math.Pow(math.Sin(math.Pi*t), 0.8) }
}
func oval(w float64) func(float64) float64 {
	return func(t float64) float64 { return w * math.Sqrt(math.Sin(math.Pi*t)) }
}
func line(float64) float64 { return 0.5 }

func pick(r *rand.Rand, names ...string) uint8 { return palette.ID(names[r.IntN(len(names))]) }

// between returns a random value in [lo, hi).
func between(r *rand.Rand, lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }

func sign(r *rand.Rand) float64 {
	if r.IntN(2) == 0 {
		return -1
	}
	return 1
}
