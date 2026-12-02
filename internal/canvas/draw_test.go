package canvas

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestTubeMatchesOriginal(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for n := range 300 {
		var pts []P
		x, y := 40.0, 40.0
		for range 2 + r.IntN(30) {
			pts = append(pts, P{X: x, Y: y, R: 0.3 + r.Float64()*4})
			x += r.Float64()*6 - 3
			y += r.Float64()*6 - 3
		}
		a, b := New(80, 80), New(80, 80)
		Tube(a, pts, 2, 1)
		tubeRef(b, pts, 2, 1)
		if !slices.Equal(a.Slot, b.Slot) || a.Clipped != b.Clipped {
			t.Fatalf("stroke %d differs from the original", n)
		}
	}
}

// tubeRef is bitsai's original Tube, kept to check the fast one against.
// Tube rasterizes a tapered stroke through pts with cylinder shading: the side
// facing the top-left light is lit, the far side falls into shade.
func tubeRef(c *Canvas, pts []P, mat uint8, depth int8) {
	if len(pts) < 2 {
		return
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		x0, y0 = math.Min(x0, p.X-p.R), math.Min(y0, p.Y-p.R)
		x1, y1 = math.Max(x1, p.X+p.R), math.Max(y1, p.Y+p.R)
	}
	for y := int(math.Floor(y0)); y <= int(math.Ceil(y1)); y++ {
		for x := int(math.Floor(x0)); x <= int(math.Ceil(x1)); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			best, light := math.Inf(1), 0.0
			for i := 0; i+1 < len(pts); i++ {
				a, b := pts[i], pts[i+1]
				dx, dy := b.X-a.X, b.Y-a.Y
				ll := dx*dx + dy*dy
				if ll == 0 {
					continue
				}
				t := math.Max(0, math.Min(1, ((px-a.X)*dx+(py-a.Y)*dy)/ll))
				qx, qy, r := a.X+t*dx, a.Y+t*dy, a.R+t*(b.R-a.R)
				if d := math.Hypot(px-qx, py-qy) - r; d < best {
					best = d
					seg := math.Sqrt(ll)
					nx, ny := -dy/seg, dx/seg // right-hand normal
					// how much this cross-section faces the light; a floor keeps strokes that run along the light from going flat
					k := -(nx + ny) / math.Sqrt2 / 0.7071
					if math.Abs(k) < 0.6 {
						k = math.Copysign(0.6, k)
					}
					light = ((px-qx)*nx + (py-qy)*ny) / r * k
				}
			}
			if best <= 0 {
				c.Set(x, y, mat, Shade(light), depth)
			}
		}
	}
}
