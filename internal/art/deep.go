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

// JellySprites are a jellyfish's looks: one beat of its bell (four frames
// squeezing, four opening), the slack bell drifting between swims, and the
// soft light it gives off. Every root is the same point in the bell.
type JellySprites struct {
	Beat, Rest []Sprite
	Halo       Sprite
}

// Jelly draws a jellyfish w pixels across: a glassy see-through bell lit at
// its edge, glowing gonads or canals inside, a scalloped rim strung with
// lights, frilled oral arms, and long fine tentacles that ripple as it swims.
func Jelly(r *rand.Rand, w float64, mat, glow uint8) JellySprites {
	j := jellyLook{w: w, mat: mat, glow: glow, arms: 3 + r.IntN(2), gonads: r.IntN(2) == 0,
		armLen: w * between(r, 0.9, 1.3), seed: between(r, 0, 6)}
	for range 5 + r.IntN(3) {
		j.tents = append(j.tents, w*between(r, 1.4, 2.4))
	}
	j.W, j.H = int(w*2.2)+8, int(w*3.2)+8
	j.cx, j.my = float64(j.W)/2, math.Floor(w*0.6)+3
	var out JellySprites
	for k := range 8 {
		s := math.Sin(math.Pi / 2 * float64(k+1) / 4) // squeezing hard ...
		if k >= 4 {
			s = math.Cos(math.Pi / 2 * float64(k-3) / 4) // ... then slowly opening
		}
		out.Beat = append(out.Beat, j.draw(s, 2*math.Pi*float64(k)/8))
	}
	for k := range 6 {
		out.Rest = append(out.Rest, j.draw(0, 2*math.Pi*float64(k)/6))
	}
	out.Halo = j.halo()
	return out
}

type jellyLook struct {
	w, armLen, seed float64
	tents           []float64 // each tentacle's length
	mat, glow       uint8
	arms            int
	gonads          bool
	W, H            int
	cx, my          float64 // the middle of the rim
}

func (j jellyLook) root() (int, int) { return int(j.cx), int(j.my - j.w*0.22) }

// draw paints the jelly with its bell squeezed by s (0 slack … 1 tight) and
// its tentacles at phase of their ripple.
func (j jellyLook) draw(s, phase float64) Sprite {
	c := canvas.New(j.W, j.H)
	alpha := make([]uint8, len(c.Px))
	put := func(x, y int, mat, slot uint8, depth int8, a float64) {
		if c.In(x, y) && c.Slot[y*c.W+x] != 0 && depth < c.Depth[y*c.W+x] {
			return
		}
		c.Set(x, y, mat, slot, depth)
		if c.In(x, y) {
			alpha[y*c.W+x] = uint8(min(255, max(0, a)))
		}
	}

	// the bell: a dome that squeezes narrower and taller, drawing its rim in
	rx, bh := j.w*(0.6-0.17*s), j.w*(0.4+0.2*s)
	pinch := 1 + 0.45*s
	half := func(u float64) float64 { return rx * math.Pow(math.Sin(math.Pi/2*min(u*pinch, 1.99)), 0.6) }
	top := j.my - bh
	rim := int(j.my)
	for y := int(top); y < rim; y++ {
		u := (float64(y) + 0.5 - top) / bh
		if u < 0 {
			continue
		}
		hw := half(u)
		for x := range c.W {
			dx := float64(x) + 0.5 - j.cx
			if math.Abs(dx) > hw {
				continue
			}
			nx := dx / hw
			switch lit := 0.55 - u*0.7 - nx*0.4; {
			case math.Abs(nx) > 1-1.2/hw || u < 1.2/bh: // the edge of the glass catches the light
				put(x, y, j.mat, palette.Light, 1, 225)
			case nx > -0.65 && nx < -0.2 && u > 0.12 && u < 0.34: // a shine on the crown
				put(x, y, j.mat, palette.Highlight, 1, 235)
			case u > 0.7 && math.Abs(nx) < 0.75: // the hollow under the bell, seen through it
				put(x, y, j.mat, palette.Shade, 1, 80)
			default:
				slot := palette.Shade
				switch {
				case lit > 0.35:
					slot = palette.Light
				case lit > -0.1:
					slot = palette.Base
				}
				put(x, y, j.mat, slot, 1, 85+120*nx*nx)
			}
		}
	}

	// inside the bell: glowing canals fanning down from the crown, and in some
	// a lit cluster of gonads at its heart (one, so it never looks like eyes)
	for _, f := range []float64{-0.8, -0.3, 0.3, 0.8} {
		for k := 0.0; k <= 1; k += 0.5 / bh {
			put(int(j.cx+f*half(k)*k*0.95), int(top+1+k*(bh-1.5)), j.glow, palette.Base, 2, 150)
		}
	}
	if j.gonads {
		a, b := max(1.2, rx*0.3), max(1, bh*0.2)
		gy := top + bh*0.42
		for y := int(gy - b - 1); y <= int(gy+b+1); y++ {
			for x := int(j.cx - a - 1); x <= int(j.cx+a+1); x++ {
				d := math.Pow((float64(x)+0.5-j.cx)/a, 2) + math.Pow((float64(y)+0.5-gy)/b, 2)
				switch {
				case d > 1.1:
				case d > 0.45:
					put(x, y, j.glow, palette.Light, 2, 225)
				default:
					put(x, y, j.glow, palette.Base, 2, 170)
				}
			}
		}
	}

	// the rim: scalloped lappets curling up at the ends, strung with lights
	rw := half(1)
	for x := int(math.Floor(j.cx - rw)); x <= int(math.Floor(j.cx+rw-0.01)); x++ {
		dx := math.Abs(float64(x) + 0.5 - j.cx)
		y := rim
		switch {
		case dx > rw-1.2:
			y-- // the edge curls up
		case x%3 == 0:
			y++ // a lappet
		}
		slot := palette.Base // a band of light, sparkling here and there
		if x%3 == 0 {
			slot = palette.Highlight
		}
		put(x, y, j.glow, slot, 3, 245)
	}

	// oral arms: frilled ribbons from the mouth, showing through the bell,
	// twisting so they swell and pinch along their length
	for a := range j.arms {
		off := float64(a) - float64(j.arms-1)/2
		x0, l := j.cx+off*rx*0.32, j.armLen*(1-0.2*s)
		y0 := j.my - bh*0.35
		for k := 0.0; k < l+bh*0.35; k++ {
			t := k / (l + bh*0.35)
			x := x0 + off*t*2.2 + math.Sin(k/3.5-phase+float64(a)*1.7+j.seed)*(0.3+1.5*t)
			wd := (0.4 + 0.9*math.Sin(math.Pi*min(1, t*1.2))) * (0.45 + 0.55*math.Abs(math.Sin(k/2.6+float64(a)+phase/2)))
			y := int(y0 + k)
			for px := int(math.Floor(x - wd)); px <= int(math.Floor(x+wd)); px++ {
				edge := px == int(math.Floor(x-wd)) || px == int(math.Floor(x+wd))
				switch {
				case edge && (px+y)%2 == 0:
					continue // the frill
				case edge && y%5 == 0:
					put(px, y, j.glow, palette.Light, 2, 230)
				case edge:
					put(px, y, j.mat, palette.Highlight, 2, 215*(1-0.5*t))
				default:
					put(px, y, j.mat, palette.Base, 2, 165*(1-0.5*t))
				}
			}
		}
	}

	// tentacles: fine threads from the rim, lagging as it squeezes, rippling
	// more toward their tips, with stinging cells that glint
	relaxed := j.w * 0.56 * 0.94
	for i, l := range j.tents {
		f := float64(i)/float64(len(j.tents)-1)*2 - 1
		x0 := j.cx + f*(rw-0.5)*0.95
		for k := 0.0; k < l; k++ {
			t := k / l
			x := x0 + (j.cx+f*relaxed-x0)*smooth(0, 0.6, t) + f*t*j.w*0.3 +
				math.Sin(k/4.5-phase+float64(i)*1.9+j.seed)*(0.2+2*t)
			px, py := int(math.Floor(x)), rim+2+int(k)
			switch {
			case k >= l-1 && i%2 == 0:
				put(px, py, j.glow, palette.Highlight, 3, 255)
			case int(k+float64(i)*3)%9 == 4 && i%2 == 1 && t > 0.2:
				put(px, py, j.glow, palette.Light, 3, 200)
			default:
				put(px, py, j.mat, palette.Light, 0, 170*(1-0.75*t))
			}
		}
	}

	for i := range c.Px {
		if c.Slot[i] != 0 {
			c.Px[i].A = alpha[i]
		}
	}
	rx0, ry0 := j.root()
	return Sprite{C: c, RootX: rx0, RootY: ry0}
}

// halo is the soft light around the bell, in stepped dithered rings.
func (j jellyLook) halo() Sprite {
	c := canvas.New(int(j.w*2.8)+4, int(j.w*2.2)+4)
	cx, cy := float64(c.W)/2, float64(c.H)*0.42
	levels := []float64{0, 18, 36, 60}
	alpha := make([]uint8, len(c.Px))
	for y := range c.H {
		for x := range c.W {
			d := math.Hypot((float64(x)+0.5-cx)/(j.w*0.6), (float64(y)+0.5-cy)/(j.w*0.48))
			lvl := (2.2 - d) / 0.45
			if lvl <= 0 {
				continue
			}
			n := int(lvl)
			if Dither(x, y, lvl-float64(n)) {
				n++
			}
			if n = min(n, 3); n > 0 {
				c.Set(x, y, j.glow, palette.Base, 0)
				alpha[y*c.W+x] = uint8(levels[n])
			}
		}
	}
	for i := range c.Px {
		c.Px[i].A = alpha[i]
	}
	return Sprite{C: c, RootX: int(cx), RootY: int(cy)}
}
