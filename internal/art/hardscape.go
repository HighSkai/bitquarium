package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// bayer is the 4×4 ordered-dither matrix: neighboring ramp colors cross-hatch
// instead of blending, the way 16-bit consoles drew gradients.
var bayer = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

// Dither reports whether pixel (x, y) takes the next color at blend mix∈[0,1].
func Dither(x, y int, mix float64) bool { return mix > (bayer[y&3][x&3]+0.5)/16 }

// Substrate draws the sand band of a w-wide pane. top(x) is how far the band
// reaches above the bottom edge in column x. The root is the bottom-left corner.
func Substrate(r *rand.Rand, w int, top func(x int) int, mat uint8, pebbles []uint8) Sprite {
	hmax := 0
	for x := range w {
		hmax = max(hmax, top(x))
	}
	c := canvas.New(w, hmax+1)
	stops := []uint8{palette.Light, palette.Base, palette.Shade, palette.Deep}
	for x := range w {
		y0 := c.H - top(x)
		for y := y0; y < c.H; y++ {
			if y == y0 {
				c.Set(x, y, mat, palette.Highlight, 0) // the lit back edge
				continue
			}
			pos := float64(y-y0) / float64(max(1, c.H-y0)) * 3
			i := min(int(pos), 2)
			slot := stops[i]
			if Dither(x, y, min(1, max(0, (pos-float64(i)-0.3)*1.6))) {
				slot = stops[i+1]
			}
			switch g := r.IntN(14); { // loose grains a shade lighter or darker
			case g == 0 && slot > palette.Deep:
				slot--
			case g == 1 && slot < palette.Light:
				slot++
			}
			c.Set(x, y, mat, slot, 0)
		}
	}
	// pebbles, bigger toward the front glass
	stones := canvas.New(c.W, c.H)
	for range w / 5 {
		x := r.IntN(w)
		y0 := c.H - top(x)
		t := r.Float64()
		y := float64(y0) + 2 + t*float64(c.H-y0-2)
		rad := 0.6 + t*1.4*r.Float64()
		canvas.Tube(stones, []canvas.P{{X: float64(x), Y: y, R: rad}, {X: float64(x) + 0.6, Y: y, R: rad}}, pebbles[r.IntN(len(pebbles))], 1)
	}
	canvas.Outline(stones)
	canvas.Composite(c, stones)
	return Sprite{C: c, RootX: 0, RootY: c.H}
}

// Rock is a faceted stone about w wide and h tall, sitting with its flat
// bottom in the sand and leaning by lean (−0.4…0.4; stones in one group lean
// the same way). Each facet catches the top-left light differently.
func Rock(r *rand.Rand, w, h, lean float64, mat uint8) Sprite {
	c := canvas.New(int(w+0.8*h)+6, int(h)+4)
	cx, base := float64(c.W)/2, float64(c.H)-1
	n := 6 + r.IntN(4)
	poly := [][2]float64{{cx - w/2, base}}
	for i := range n {
		a := math.Pi * (float64(i) + between(r, 0.2, 0.8)) / float64(n)
		k := between(r, 0.72, 1)
		y := base - math.Sin(a)*h*k
		poly = append(poly, [2]float64{cx - math.Cos(a)*w/2*k + lean*(base-y), y})
	}
	poly = append(poly, [2]float64{cx + w/2, base})

	// facets: each pixel takes the slot of its nearest seed, so facets are crisp-edged polygons
	type facet struct {
		x, y float64
		slot uint8
	}
	var facets []facet
	for range 4 + r.IntN(4) {
		fx, fy := cx+between(r, -0.45, 0.45)*w, base-between(r, 0.1, 0.95)*h
		nx := (fx-cx)/(w/2) + between(r, -0.4, 0.4)
		ny := (fy-(base-h/2))/(h/2) + between(r, -0.4, 0.4) - 0.3
		light := (-nx*0.6 - ny*0.8 + 0.1) / math.Sqrt(nx*nx+ny*ny+1)
		facets = append(facets, facet{fx, fy, canvas.Shade(light)})
	}
	for y := range c.H {
		for x := range c.W {
			px, py := float64(x)+0.5, float64(y)+0.5
			if !inside(poly, px, py) {
				continue
			}
			best, slot := math.Inf(1), palette.Base
			for _, f := range facets {
				if d := math.Hypot(px-f.x, py-f.y); d < best {
					best, slot = d, f.slot
				}
			}
			switch g := r.IntN(9); { // grain
			case g == 0 && slot > palette.Deep:
				slot--
			case g == 1 && slot < palette.Highlight:
				slot++
			}
			c.Set(x, y, mat, slot, 0)
		}
	}
	// a pale vein or two, like seiryu stone
	for range r.IntN(3) {
		y := base - between(r, 0.2, 0.8)*h
		slope := between(r, -0.4, 0.4)
		for x := range c.W {
			yy := int(y + slope*(float64(x)-cx))
			if c.Filled(x, yy) && r.IntN(5) > 0 {
				c.Restyle(x, yy, palette.Light)
			}
		}
	}
	// attach points on the highest ledges
	var attach [][2]int
	for _, p := range poly[1 : len(poly)-1] {
		if base-p[1] > h*0.55 {
			attach = append(attach, [2]int{int(p[0]), int(p[1]) + 2})
		}
	}
	return finish(c, cx, base, attach, true)
}

// inside is the even-odd point-in-polygon test.
func inside(poly [][2]float64, x, y float64) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// Wood is a branching piece of driftwood about h tall, leaning to one side,
// with roots spreading over the sand. Forks become attach points.
func Wood(r *rand.Rand, h float64, mat uint8) Sprite {
	c := canvas.New(int(h*3)+12, int(h*1.7)+12)
	rx, ry := float64(c.W)/2, float64(c.H)-h*0.25-6
	var attach [][2]int
	var branch func(x, y, a, length, rad float64, depth int)
	branch = func(x, y, a, length, rad float64, depth int) {
		pts := []canvas.P{{X: x, Y: y, R: rad}}
		for i := 1; i <= 3; i++ {
			ang := a + between(r, -0.35, 0.35)
			x += math.Sin(ang) * length / 3
			y -= math.Cos(ang) * length / 3
			pts = append(pts, canvas.P{X: x, Y: y, R: rad * (1 - 0.15*float64(i))})
		}
		canvas.Tube(c, canvas.Spline(pts, 1), mat, int8(depth))
		if depth == 0 || rad < 1 {
			return
		}
		attach = append(attach, [2]int{int(x), int(y)})
		for range 2 + r.IntN(2) {
			branch(x, y, a+sign(r)*between(r, 0.3, 0.9), length*between(r, 0.55, 0.8), rad*0.65, depth-1)
		}
	}
	lean := sign(r) * between(r, 0.25, 0.65)
	branch(rx, ry, lean, h*0.42, between(r, 3.6, 5), 3)
	if r.IntN(2) == 0 { // a second, shorter trunk leaning the other way
		branch(rx, ry, -lean*between(r, 0.8, 1.4), h*0.3, between(r, 2.4, 3.2), 2)
	}
	for range 2 + r.IntN(2) { // roots
		branch(rx, ry, sign(r)*between(r, 1.6, 1.9), between(r, 6, 14), 1.6, 0)
	}
	return finish(c, rx, ry, attach, true)
}
