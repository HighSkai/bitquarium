package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// plantCanvas fits a plant reaching up to reach pixels to either side and h
// up, with room for leaves that droop below the root. finish crops the rest.
func plantCanvas(reach, h float64) (*canvas.Canvas, float64, float64) {
	c := canvas.New(int(2*reach)+12, int(h*1.4)+12)
	return c, float64(c.W) / 2, h + 6
}

// Vallisneria: long ribbon leaves from one crown, the background grass.
func Vallisneria(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h, h)
	mat := pick(r, "fresh green", "spring green", "willow green", "summer green")
	for range 4 + r.IntN(5) {
		leaf(c, rx+between(r, -3, 3), ry, between(r, -0.3, 0.3), h*between(r, 0.55, 1), between(r, -0.8, 0.8),
			ribbon(between(r, 0.9, 1.3)), mat, int8(r.IntN(8)))
	}
	return finish(c, rx, ry, nil, true)
}

// StemPlant: cabomba or rotala, upright stems with a pair of fine leaves on
// each side of every node; red rotala turns red toward the light.
func StemPlant(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h*0.5, h)
	green := pick(r, "fresh green", "spring green", "summer green")
	tip := green
	if r.IntN(3) == 0 {
		tip = pick(r, "red", "crimson", "coral")
	}
	for range 2 + r.IntN(3) {
		stem := leaf(c, rx+between(r, -h*0.1, h*0.1), ry, between(r, -0.12, 0.12), h*between(r, 0.6, 1), between(r, -0.25, 0.25), line, green, 0)
		for i := 5; i < len(stem); i += 4 {
			t := float64(i) / float64(len(stem))
			mat := green
			if t > 0.45 {
				mat = tip
			}
			n := stem[i]
			reach := 5.5 * (1 - 0.45*t)
			for _, side := range []float64{-1, 1} {
				for _, a := range []float64{0.85, 1.3} {
					a *= side
					canvas.Tube(c, []canvas.P{{X: n.X, Y: n.Y, R: 0.5}, {X: n.X + math.Sin(a)*reach, Y: n.Y - math.Cos(a)*reach, R: 0.5}}, mat, 1)
				}
			}
		}
	}
	canvas.Thin(c)
	return finish(c, rx, ry, nil, false)
}

// Sword: a rosette of broad pointed leaves on stalks, the centerpiece plant.
func Sword(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h*1.1, h)
	mat := pick(r, "fresh green", "leaf green", "summer green")
	n := 8 + r.IntN(6)
	wide := between(r, 3, 4.2)
	blade := func(t float64) float64 {
		if t < 0.25 {
			return 0.5 // stalk
		}
		return wide * math.Pow(math.Sin(math.Pi*(t-0.25)/0.75), 0.75)
	}
	for i := range n {
		a := 1.1 * (float64(i)/float64(n-1)*2 - 1) * between(r, 0.8, 1)
		leaf(c, rx, ry, a, h*between(r, 0.7, 1)*(1-0.3*math.Abs(a)), a*0.4, blade, mat, int8(10-4*math.Abs(a)))
	}
	return finish(c, rx, ry, nil, true)
}

// Crypt: a low rosette of broad, wavy, olive or bronze leaves.
func Crypt(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h*1.1, h)
	mat := pick(r, "olive green", "leaf green", "dark leaf", "olive green", "copper")
	n := 5 + r.IntN(4)
	wide := between(r, 2.2, 3.2)
	wavy := func(t float64) float64 { return lance(wide)(t) * (1 + 0.15*math.Sin(t*14)) }
	for i := range n {
		a := 0.8 * (float64(i)/float64(n-1)*2 - 1)
		leaf(c, rx, ry, a, h*between(r, 0.6, 1), a*0.5, wavy, mat, int8(10-4*math.Abs(a)))
	}
	return finish(c, rx, ry, nil, true)
}

// JavaFern grows from a rhizome tied to wood or rock: narrow wavy blades.
func JavaFern(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h, h)
	mat := pick(r, "dark leaf", "fern green", "leaf green")
	for range 4 + r.IntN(4) {
		a, w := between(r, -0.9, 0.9), between(r, 1.4, 2)
		wavy := func(t float64) float64 { return lance(w)(t) * (1 + 0.18*math.Sin(t*18)) }
		leaf(c, rx, ry, a, h*between(r, 0.6, 1), a*0.6, wavy, mat, int8(r.IntN(6)))
	}
	canvas.Tube(c, []canvas.P{{X: rx - 3, Y: ry, R: 1}, {X: rx + 3, Y: ry, R: 1}}, palette.ID("elm bark"), 7) // rhizome
	return finish(c, rx, ry, nil, true)
}

// Anubias: a few dark, glossy, oval leaves on short stalks, tied to wood or rock.
func Anubias(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h*1.2, h)
	mat := pick(r, "dark leaf", "glossy green")
	for range 3 + r.IntN(4) {
		a := between(r, -1.2, 1.2)
		stalk := leaf(c, rx, ry, a, h*0.3, 0, line, mat, 0)
		end := stalk[len(stalk)-1]
		leaf(c, end.X, end.Y, a, h*between(r, 0.55, 0.75), a*0.3, oval(between(r, 2.4, 3.2)), mat, int8(r.IntN(6)+1))
	}
	return finish(c, rx, ry, nil, true)
}

// Moss: a fuzzy dark clump spread over a ledge.
func Moss(r *rand.Rand, w float64) Sprite {
	c, rx, ry := plantCanvas(w, w*0.6)
	mat := pick(r, "moss", "deep moss")
	for y := range c.H {
		for x := range c.W {
			dx, dy := (float64(x)-rx)/(w/2), (float64(y)-ry+w*0.12)/(w*0.3)
			if d := dx*dx + dy*dy; d < 1 && r.Float64() > d*0.7 {
				c.Set(x, y, mat, canvas.Shade(-(dx+dy)*0.6+between(r, -0.5, 0.5)), 0)
			}
		}
	}
	return finish(c, rx, ry, nil, true)
}

// Hairgrass: a tuft of thin blades for the front carpet.
func Hairgrass(r *rand.Rand, h float64) Sprite {
	c, rx, ry := plantCanvas(h, h)
	mat := pick(r, "spring green", "fresh green")
	for range 8 + r.IntN(9) {
		leaf(c, rx+between(r, -2, 2), ry, between(r, -0.5, 0.5), h*between(r, 0.4, 1), between(r, -0.4, 0.4), line, mat, int8(r.IntN(4)))
	}
	canvas.Thin(c)
	return finish(c, rx, ry, nil, false)
}

// Marimo: a fuzzy green moss ball resting on the sand.
func Marimo(r *rand.Rand, rad float64) Sprite {
	c, rx, ry := plantCanvas(rad, rad*2)
	mat := palette.ID("moss")
	cy := ry - rad
	for y := range c.H {
		for x := range c.W {
			dx, dy := float64(x)+0.5-rx, float64(y)+0.5-cy
			if math.Hypot(dx, dy) < rad+between(r, -0.6, 0.6) {
				c.Set(x, y, mat, canvas.Shade(-(dx+dy)/(rad*math.Sqrt2)*1.2+between(r, -0.3, 0.3)), 0)
			}
		}
	}
	return finish(c, rx, ry, nil, true)
}
