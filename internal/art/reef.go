package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// LiveRock is a faceted reef rock with purple coralline algae growing in patches.
func LiveRock(r *rand.Rand, w, h, lean float64) Sprite {
	s := Rock(r, w, h, lean, palette.ID("live rock"))
	coralline := palette.ID("coralline")
	c := s.C
	for range 2 + r.IntN(4) {
		cx, cy, rad := r.Float64()*float64(c.W), r.Float64()*float64(c.H), between(r, 2, 5)
		for y := range c.H {
			for x := range c.W {
				i := y*c.W + x
				if d := math.Hypot(float64(x)-cx, float64(y)-cy); d < rad*between(r, 0.7, 1.1) && c.Slot[i] > palette.Outline {
					c.Set(x, y, coralline, c.Slot[i], c.Depth[i])
				}
			}
		}
	}
	return s
}

// Staghorn is a branching acropora with paler, sometimes colored growing tips.
func Staghorn(r *rand.Rand, h float64, body, tip uint8) Sprite {
	c, rx, ry := plantCanvas(h, h)
	var branch func(x, y, a, length, rad float64, depth int)
	branch = func(x, y, a, length, rad float64, depth int) {
		pts := path(x, y, a, length, between(r, -0.3, 0.3))
		for i := range pts {
			pts[i].R = rad * (1 - 0.3*float64(i)/float64(len(pts)))
		}
		canvas.Tube(c, pts, body, int8(depth))
		end := pts[len(pts)-1]
		if depth == 0 || rad < 0.9 {
			canvas.Tube(c, []canvas.P{{X: end.X, Y: end.Y, R: rad}, {X: end.X + math.Sin(a)*2, Y: end.Y - math.Cos(a)*2, R: rad * 0.8}}, tip, 9)
			return
		}
		for range 2 + r.IntN(2) {
			branch(end.X, end.Y, a+between(r, -0.75, 0.75), length*between(r, 0.5, 0.75), rad*0.82, depth-1)
		}
	}
	for range 2 + r.IntN(3) {
		branch(rx+between(r, -3, 3), ry, between(r, -0.6, 0.6), h*0.3, between(r, 2.2, 3), 3)
	}
	return finish(c, rx, ry, nil, true)
}

// Brain is a dome coral with a winding groove pattern.
func Brain(r *rand.Rand, w float64, mat uint8) Sprite {
	h := w * between(r, 0.45, 0.6)
	c, rx, ry := plantCanvas(w/2, h)
	seed := r.Uint64()
	for y := range c.H {
		for x := range c.W {
			dx, dy := (float64(x)+0.5-rx)/(w/2), (ry-float64(y)-0.5)/h
			if dy < 0 || dx*dx+dy*dy > 1 {
				continue
			}
			slot := canvas.Shade(-dx*0.7 + dy*0.9 - 0.2)
			n := 2.5 * (valueNoise2(seed, float64(x)/5, float64(y)/5) + 0.5*valueNoise2(seed+1, float64(x)/2.5, float64(y)/2.5))
			if math.Abs(math.Sin(float64(x)*0.55+n*3)) < 0.35 {
				slot = max(palette.Deep, slot-2) // the groove
			}
			c.Set(x, y, mat, slot, 0)
		}
	}
	return finish(c, rx, ry, nil, true)
}

// Mushrooms is a small cluster of flat disc corals.
func Mushrooms(r *rand.Rand, w float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(w, w*0.6)
	for range 2 + r.IntN(4) {
		cx, cy := rx+between(r, -w/2, w/2), ry-between(r, 0, w*0.35)
		rad := between(r, 3, 5.5)
		for y := range c.H {
			for x := range c.W {
				dx, dy := float64(x)+0.5-cx, (float64(y)+0.5-cy)*2.2
				if d := math.Hypot(dx, dy); d < rad {
					slot := canvas.Shade(-(dx+dy)/rad*0.6 + 0.1)
					if d < 0.9 || int(math.Atan2(dy, dx)*3)%2 == 0 && d > rad*0.5 { // the mouth and the radial ridges
						slot = max(palette.Deep, slot-1)
					}
					c.Set(x, y, mat, slot, int8(cy))
				}
			}
		}
	}
	return finish(c, rx, ry, nil, true)
}

// Zoanthids are a carpet of tiny polyps, each a colored ring around a contrasting middle.
func Zoanthids(r *rand.Rand, w float64, rim, middle uint8) Sprite {
	c, rx, ry := plantCanvas(w, w*0.5)
	for range int(w * 1.5) {
		cx, cy := rx+between(r, -w/2, w/2), ry-between(r, 0, w*0.3)
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				mat, slot := rim, palette.Base
				if dx == 0 && dy == 0 {
					mat, slot = middle, palette.Light
				} else if dx+dy < 0 {
					slot = palette.Light
				}
				c.Set(int(cx)+dx, int(cy)+dy, mat, slot, int8(cy))
			}
		}
	}
	return finish(c, rx, ry, nil, true)
}

// Toadstool is a leather coral: a pale stalk under a broad, fuzzy cap.
func Toadstool(r *rand.Rand, h float64, cap uint8) Sprite {
	c, rx, ry := plantCanvas(h*0.8, h)
	stalk := pick(r, "pumice", "cream leaf", "deadwood")
	top := ry - h*0.6
	canvas.Tube(c, []canvas.P{{X: rx, Y: ry, R: h * 0.14}, {X: rx + between(r, -2, 2), Y: top, R: h * 0.1}}, stalk, 0)
	cw, ch := h*between(r, 0.65, 0.8), h*0.22
	for y := range c.H {
		for x := range c.W {
			dx, dy := (float64(x)+0.5-rx)/cw, (float64(y)+0.5-top)/ch
			if dx*dx+dy*dy < 1 && dy < 0.5 {
				slot := canvas.Shade(-dx*0.4 - dy*0.9 + between(r, -0.35, 0.35)) // fuzzy with polyps
				c.Set(x, y, cap, slot, 1)
			}
		}
	}
	return finish(c, rx, ry, nil, true)
}

// SeaFan is a flat gorgonian fan of fine branches.
func SeaFan(r *rand.Rand, h float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(h*1.2, h)
	var branch func(x, y, a, length float64, depth int)
	branch = func(x, y, a, length float64, depth int) {
		a = max(-1.2, min(1.2, a)) // fans spread sideways but never droop
		pts := leaf(c, x, y, a, length, between(r, -0.2, 0.2), line, mat, 0)
		if depth == 0 {
			return
		}
		end := pts[len(pts)-1]
		branch(end.X, end.Y, a-between(r, 0.15, 0.35), length*between(r, 0.72, 0.88), depth-1)
		branch(end.X, end.Y, a+between(r, 0.15, 0.35), length*between(r, 0.72, 0.88), depth-1)
	}
	canvas.Tube(c, []canvas.P{{X: rx, Y: ry, R: 1.2}, {X: rx, Y: ry - h*0.12, R: 0.8}}, mat, 1)
	branch(rx, ry-h*0.12, between(r, -0.15, 0.15), h*0.16, 6) // six ever-shorter levels add up to about h
	canvas.Thin(c)
	return finish(c, rx, ry, nil, false)
}

// Anemone is a bubble-tip anemone: a short column under swaying, bulb-tipped tentacles.
func Anemone(r *rand.Rand, h float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(h, h)
	canvas.Tube(c, []canvas.P{{X: rx, Y: ry, R: h * 0.25}, {X: rx, Y: ry - h*0.2, R: h * 0.22}}, palette.ID("pumice"), 0)
	n := 16 + r.IntN(9)
	for i := range n {
		a := 1.35*(float64(i)/float64(n-1)*2-1) + between(r, -0.1, 0.1)
		bulb := func(t float64) float64 { return 1.1 + 1*smooth(0.65, 1, t) }
		leaf(c, rx+a*h*0.12, ry-h*0.2, a, h*between(r, 0.45, 0.65), a*0.3+between(r, -0.3, 0.3), bulb, mat, int8(8-4*math.Abs(a)))
	}
	return finish(c, rx, ry, nil, true)
}

// Urchin is a round sea urchin bristling with spines, resting on the sand.
func Urchin(r *rand.Rand, rad float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(rad*2.4, rad*2.6)
	cy := ry - rad*0.8
	n := 16 + r.IntN(8)
	for i := range n { // spines first, behind the body
		a := (float64(i) + between(r, -0.3, 0.3)) / float64(n) * 2 * math.Pi
		dx, dy := math.Cos(a), math.Sin(a)
		if dy > 0.3 {
			continue // not down into the sand
		}
		l := rad * between(r, 0.9, 1.5)
		canvas.Tube(c, []canvas.P{{X: rx + dx*rad*0.8, Y: cy + dy*rad*0.7, R: 0.5}, {X: rx + dx*(rad+l), Y: cy + dy*(rad*0.85+l), R: 0.5}}, mat, 0)
	}
	for y := range c.H {
		for x := range c.W {
			dx, dy := float64(x)+0.5-rx, (float64(y)+0.5-cy)/0.85
			if dx*dx+dy*dy < rad*rad && float64(y) <= ry {
				c.Set(x, y, mat, canvas.Shade(-(dx+dy)/rad*0.8), 1)
			}
		}
	}
	return finish(c, rx, ry, nil, true)
}

// Caulerpa is grape caulerpa: upright stems carrying little bead-like grapes.
func Caulerpa(r *rand.Rand, h float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(h*0.6, h)
	for range 3 + r.IntN(4) {
		stem := leaf(c, rx+between(r, -h*0.15, h*0.15), ry, between(r, -0.3, 0.3), h*between(r, 0.5, 1), between(r, -0.4, 0.4), line, mat, 0)
		for i := 3; i < len(stem); i++ {
			if r.IntN(2) == 0 {
				continue
			}
			p := stem[i]
			x, y := p.X+between(r, -2, 2), p.Y+between(r, -1, 1)
			canvas.Tube(c, []canvas.P{{X: x, Y: y, R: 1}, {X: x + 0.4, Y: y, R: 1}}, mat, 1)
		}
	}
	return finish(c, rx, ry, nil, true)
}

// valueNoise2 is smooth 2-D value noise in [-1, 1].
func valueNoise2(seed uint64, x, y float64) float64 {
	ix, iy := math.Floor(x), math.Floor(y)
	fx, fy := x-ix, y-iy
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	v := func(dx, dy float64) float64 {
		return hashXY(int(ix+dx)^int(seed), int(iy+dy)+int(seed>>32))*2 - 1
	}
	top := v(0, 0) + (v(1, 0)-v(0, 0))*fx
	bot := v(0, 1) + (v(1, 1)-v(0, 1))*fx
	return top + (bot-top)*fy
}
