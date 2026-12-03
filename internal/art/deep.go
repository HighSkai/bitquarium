package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

func init() {
	Colors["seapen"] = []string{"coral", "orange", "lilac", "hot pink"}
	Colors["sponge"] = []string{"pumice", "crackle white", "stone"}
	Colors["blackcoral"] = []string{"burgundy", "lava", "purple"}
	Colors["jelly"] = []string{"lilac", "porcelain", "hot pink"}
}

// SeaPen is a feather of paired leaflets on a stalk. If glow isn't 0, its
// upper leaflets glow, as many deep sea pens do.
func SeaPen(r *rand.Rand, h float64, mat, glow uint8) Sprite {
	c, rx, ry := plantCanvas(h*0.35, h)
	stalk := leaf(c, rx, ry, between(r, -0.1, 0.1), h, between(r, -0.2, 0.2), func(t float64) float64 { return 0.9 - 0.4*t }, mat, 1)
	for i := len(stalk) / 3; i < len(stalk); i += 2 {
		t := float64(i) / float64(len(stalk))
		m := mat
		if glow != 0 && t > 0.7 {
			m = glow
		}
		n := stalk[i]
		reach := 4 * math.Sin(math.Pi*(t-0.25)/0.75)
		for _, side := range []float64{-1, 1} {
			canvas.Tube(c, []canvas.P{{X: n.X, Y: n.Y, R: 0.5}, {X: n.X + side*reach, Y: n.Y - reach*0.6, R: 0.5}}, m, 0)
		}
	}
	canvas.Thin(c)
	return finish(c, rx, ry, nil, false)
}

// Sponge is a glass sponge: a tall vase of lattice, open at the top.
func Sponge(r *rand.Rand, h float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(h*0.4, h)
	w := h * between(r, 0.22, 0.32)
	for y := range c.H {
		t := (ry - float64(y)) / h
		if t < 0 || t > 1 {
			continue
		}
		half := w * (0.35 + 0.65*math.Sqrt(math.Sin(math.Pi*min(t*0.85, 1)))) / 2 // narrow foot, swollen middle, flared rim
		for x := range c.W {
			dx := float64(x) + 0.5 - rx
			if math.Abs(dx) > half {
				continue
			}
			edge := math.Abs(dx) > half-1.2 || t > 0.96
			if !edge && (2*x+y)%5 == 0 {
				continue // the lattice
			}
			slot := canvas.Shade(-dx/half*0.8 + 0.1)
			if t > 0.96 && math.Abs(dx) < half-1 {
				slot = palette.Deep // the dark open mouth
			}
			c.Set(x, y, mat, slot, 0)
		}
	}
	return finish(c, rx, ry, nil, true)
}

// TubeWorms is a cluster of white tubes topped with red plumes, the kind
// that crowds around hydrothermal vents.
func TubeWorms(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h*0.5, h)
	tube, plume := palette.ID("crackle white"), palette.ID("crimson")
	for range 5 + r.IntN(6) {
		pts := leaf(c, rx+between(r, -h*0.2, h*0.2), ry, between(r, -0.25, 0.25), h*between(r, 0.5, 1), between(r, -0.3, 0.3), func(float64) float64 { return 0.8 }, tube, int8(r.IntN(4)))
		top := pts[len(pts)-1]
		canvas.Tube(c, []canvas.P{{X: top.X, Y: top.Y - 1, R: 1.4}, {X: top.X + 0.5, Y: top.Y - 2, R: 1.2}}, plume, 8)
	}
	return finish(c, rx, ry, nil, true)
}

// Vent is a hydrothermal vent chimney: a rough, tapering stack of mineral.
// Short ones are stubbier, so a field of them reads as a range of little
// mounds around the tall ones. Its one attach point is the mouth the smoke
// comes out of.
func Vent(r *rand.Rand, h float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(h*0.4+3, h*1.2) // headroom for the rounded cap
	var pts []canvas.P
	x := rx
	for i := 0; i <= 12; i++ {
		t := float64(i) / 12
		pts = append(pts, canvas.P{X: x, Y: ry - t*h, R: (2.5 + h*0.13) * (1 - 0.5*t) * between(r, 0.75, 1.2)})
		x += between(r, -1, 1) * min(1, h/60)
	}
	canvas.Tube(c, canvas.Spline(pts, 1), mat, 0)
	c.Erase(func(_, y int) bool { return float64(y) > ry }) // flat where it meets the silt
	top := pts[len(pts)-1]
	return finish(c, rx, ry, [][2]int{{int(top.X), int(top.Y) - 1}}, true)
}

// Jelly returns a jellyfish relaxed and mid-pulse: a see-through bell with a
// glowing rim and trailing tentacles. Each root is the middle of the bell.
func Jelly(r *rand.Rand, w float64, mat, glow uint8) [2]Sprite {
	var out [2]Sprite
	waves := between(r, 0, 6)
	for f := range out {
		c := canvas.New(int(w)+8, int(w*2.2)+8)
		cx, cy := float64(c.W)/2, w*0.5+3
		rx, ry := w/2, w*0.38
		if f == 1 { // squeezed: narrower and taller
			rx, ry = w*0.4, w*0.48
		}
		for y := range c.H {
			for x := range c.W {
				dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
				if dy > 0 || dx*dx+dy*dy > 1 {
					continue
				}
				m, slot := mat, canvas.Shade(-dx*0.5-dy*0.8-0.2)
				if dy > -0.2 {
					m, slot = glow, palette.Base // the glowing rim
				}
				c.Set(x, y, m, slot, 1)
			}
		}
		for i := range 5 {
			x0 := cx + (float64(i)/4*2-1)*rx*0.8
			for k := 0; k < int(w*1.3); k++ {
				x := x0 + math.Sin(float64(k)/3+float64(i)+waves+float64(f))*1.2
				c.Set(int(x), int(cy)+1+k, mat, palette.Light, 0)
			}
		}
		for i, px := range c.Px { // see-through, except the living light
			if px.A != 0 && !palette.Glow(c.Mat[i]) {
				c.Px[i].A = 170
			}
		}
		out[f] = Sprite{C: c, RootX: int(cx), RootY: int(cy)}
	}
	return out
}
