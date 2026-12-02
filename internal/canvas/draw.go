package canvas

import (
	"math"

	"github.com/HighSkai/bitquarium/internal/palette"
)

// P is a point on a stroke's centerline with the stroke's radius there.
type P struct{ X, Y, R float64 }

// Shade maps a light value (+1 faces the top-left light, -1 faces away) to a ramp slot.
func Shade(l float64) uint8 {
	switch {
	case l > 0.7:
		return palette.Highlight
	case l > 0.25:
		return palette.Light
	case l > -0.3:
		return palette.Base
	case l > -0.7:
		return palette.Shade
	}
	return palette.Deep
}

// Spline returns points every ~step px along a Catmull-Rom curve through ctrl.
func Spline(ctrl []P, step float64) []P {
	n := len(ctrl)
	var out []P
	for i := 0; i+1 < n; i++ {
		p0, p1, p2, p3 := ctrl[max(i-1, 0)], ctrl[i], ctrl[i+1], ctrl[min(i+2, n-1)]
		steps := max(1, int(math.Hypot(p2.X-p1.X, p2.Y-p1.Y)/step))
		for s := 0; s < steps; s++ {
			t := float64(s) / float64(steps)
			cr := func(a, b, c, d float64) float64 {
				return 0.5 * (2*b + (c-a)*t + (2*a-5*b+4*c-d)*t*t + (3*b-a-3*c+d)*t*t*t)
			}
			out = append(out, P{cr(p0.X, p1.X, p2.X, p3.X), cr(p0.Y, p1.Y, p2.Y, p3.Y), p1.R + (p2.R-p1.R)*t})
		}
	}
	return append(out, ctrl[n-1])
}

// Tube rasterizes a tapered stroke through pts with cylinder shading: the side
// facing the top-left light is lit, the far side falls into shade.
//
// Each segment only visits the pixels near it, so long strokes stay fast; a
// pixel takes the nearest segment that covers it, as if every segment were checked.
func Tube(c *Canvas, pts []P, mat uint8, depth int8) {
	if len(pts) < 2 {
		return
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		x0, y0 = math.Min(x0, p.X-p.R), math.Min(y0, p.Y-p.R)
		x1, y1 = math.Max(x1, p.X+p.R), math.Max(y1, p.Y+p.R)
	}
	bx, by := int(math.Floor(x0)), int(math.Floor(y0))
	bw, bh := int(math.Ceil(x1))-bx+1, int(math.Ceil(y1))-by+1
	best, light := make([]float64, bw*bh), make([]float64, bw*bh)
	for i := range best {
		best[i] = math.Inf(1)
	}
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		dx, dy := b.X-a.X, b.Y-a.Y
		ll := dx*dx + dy*dy
		if ll == 0 {
			continue
		}
		seg := math.Sqrt(ll)
		nx, ny := -dy/seg, dx/seg // right-hand normal
		// how much this cross-section faces the light; a floor keeps strokes that run along the light from going flat
		k := -(nx + ny) / math.Sqrt2 / 0.7071
		if math.Abs(k) < 0.6 {
			k = math.Copysign(0.6, k)
		}
		r := math.Max(a.R, b.R)
		sx0, sx1 := max(bx, int(math.Floor(math.Min(a.X, b.X)-r))), min(bx+bw-1, int(math.Ceil(math.Max(a.X, b.X)+r)))
		sy0, sy1 := max(by, int(math.Floor(math.Min(a.Y, b.Y)-r))), min(by+bh-1, int(math.Ceil(math.Max(a.Y, b.Y)+r)))
		for y := sy0; y <= sy1; y++ {
			for x := sx0; x <= sx1; x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				t := math.Max(0, math.Min(1, ((px-a.X)*dx+(py-a.Y)*dy)/ll))
				qx, qy, rt := a.X+t*dx, a.Y+t*dy, a.R+t*(b.R-a.R)
				j := (y-by)*bw + x - bx
				if d := math.Hypot(px-qx, py-qy) - rt; d < best[j] {
					best[j] = d
					light[j] = ((px-qx)*nx + (py-qy)*ny) / rt * k
				}
			}
		}
	}
	for j, d := range best {
		if d <= 0 {
			c.Set(bx+j%bw, by+j/bw, mat, Shade(light[j]), depth)
		}
	}
}

// Outline darkens the bottom and right edges of every shape to its material's
// outline color. The lit top-left edges stay open, as the shading rules ask.
func Outline(c *Canvas) {
	var edge []int
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if c.Filled(x, y) && (!c.Filled(x+1, y) || !c.Filled(x, y+1)) {
				edge = append(edge, y*c.W+x)
			}
		}
	}
	for _, i := range edge {
		c.put(i, c.Mat[i], palette.Outline, c.Depth[i])
	}
}

// Thin drops the corner pixel of L-shaped steps in 1 px lines (the
// "pixel-perfect" stroke rule). The two pixels it joined stay diagonal
// neighbors, so the line stays connected.
func Thin(c *Canvas) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if !c.Filled(x, y) {
				continue
			}
			n := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if (dx != 0 || dy != 0) && c.Filled(x+dx, y+dy) {
						n++
					}
				}
			}
			h := c.Filled(x-1, y) || c.Filled(x+1, y)
			v := c.Filled(x, y-1) || c.Filled(x, y+1)
			if n == 2 && h && v {
				c.clear(y*c.W + x)
			}
		}
	}
}

// Despeckle fixes pixels that share a material with none of their 8
// neighbors: alone in empty space they go, inside another material they
// take that material.
func Despeckle(c *Canvas) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			i := y*c.W + x
			if c.Slot[i] == 0 {
				continue
			}
			empty, other, same := 0, -1, false
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					switch j := (y+dy)*c.W + x + dx; {
					case !c.Filled(x+dx, y+dy):
						empty++
					case c.Mat[j] == c.Mat[i]:
						same = true
					default:
						other = j
					}
				}
			}
			switch {
			case same:
			case empty >= 5 || other < 0:
				c.clear(i)
			default:
				c.put(i, c.Mat[other], c.Slot[other], c.Depth[other])
			}
		}
	}
}
