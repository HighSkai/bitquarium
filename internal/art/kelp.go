package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

func init() {
	Colors["kelp"] = []string{"kelp", "dark kelp"}
	Colors["red algae"] = []string{"crimson", "burgundy", "coral"}
	Colors["seastar"] = []string{"ochre", "persimmon", "purple", "coral"}
	Colors["litter"] = []string{"dead leaf", "rust", "copper", "ochre"}
}

// Kelp is a strand of giant kelp h tall: a thin stipe swaying up from a
// holdfast of root-like claws, with a blade off alternate sides every few
// pixels, each on a little gas bladder that holds it up toward the light.
func Kelp(r *rand.Rand, h float64, mat uint8) Sprite {
	c, rx, ry := plantCanvas(h*0.3+14, h)
	stipe := leaf(c, rx, ry, between(r, -0.08, 0.08), h, between(r, -0.3, 0.3), func(float64) float64 { return 0.6 }, mat, 2)
	side := sign(r)
	for i := 4; i < len(stipe)-1; i += 2 + r.IntN(2) {
		p, t := stipe[i], float64(i)/float64(len(stipe))
		n := between(r, 7, 11) * (0.6 + 0.4*math.Sin(math.Pi*min(1, t*1.3)))
		leaf(c, p.X, p.Y, side*between(r, 0.5, 0.9), n, side*between(r, -0.5, 0.1), lance(between(r, 1, 1.5)), mat, int8(r.IntN(2)))
		c.Set(int(p.X+side), int(p.Y), mat, palette.Highlight, 3) // the bladder
		side = -side
	}
	for range 4 + r.IntN(3) { // the holdfast
		leaf(c, rx, ry-1, sign(r)*between(r, 1.2, 2.2), between(r, 3, 5), 0, line, mat, 1)
	}
	return finish(c, rx, ry, nil, true)
}

// SeaStar is a five-armed sea star lying on the sand, seen from a low angle,
// so it is wide and squat.
func SeaStar(r *rand.Rand, rad float64, mat uint8) Sprite {
	c := canvas.New(int(rad*2)+6, int(rad)+6)
	cx, cy := float64(c.W)/2, float64(c.H)-3-rad*0.35
	turn := between(r, 0, 2*math.Pi/5)
	for i := range 5 {
		a := turn + float64(i)*2*math.Pi/5
		tip := canvas.P{X: cx + math.Cos(a)*rad, Y: cy + math.Sin(a)*rad*0.4, R: 0.6}
		canvas.Tube(c, []canvas.P{{X: cx, Y: cy, R: rad * 0.32}, tip}, mat, int8(math.Round(math.Sin(a)*2)))
	}
	return finish(c, cx, float64(c.H)-2, nil, true)
}

// HangingRoots are the roots of a flooded forest's trees reaching down
// through the water from above, h long. The root is at the top.
func HangingRoots(r *rand.Rand, h float64, mat uint8) Sprite {
	c := canvas.New(int(h*1.6)+16, int(h*1.6)+12) // roomy: branches can reach past the strand they leave
	rx, ry := float64(c.W)/2, 3.0
	var strand func(x, y, a, length, rad float64, depth int)
	strand = func(x, y, a, length, rad float64, depth int) {
		pts := leaf(c, x, y, a, length, between(r, -0.4, 0.4), func(t float64) float64 { return rad * (1 - 0.6*t) }, mat, int8(depth))
		if depth == 0 {
			return
		}
		for range 1 + r.IntN(2) {
			p := pts[len(pts)/2+r.IntN(len(pts)/2)]
			strand(p.X, p.Y, math.Pi+sign(r)*between(r, 0.15, 0.5), length*between(r, 0.3, 0.55), rad*0.6, depth-1)
		}
	}
	for range 2 + r.IntN(3) {
		strand(rx+between(r, -h*0.12, h*0.12), ry, math.Pi+between(r, -0.2, 0.2), h*between(r, 0.55, 0.95), between(r, 1, 1.6), 2)
	}
	return finish(c, rx, ry, nil, true)
}

// Litter is a drift of fallen leaves lying on the sand, about w wide.
func Litter(r *rand.Rand, w float64) Sprite {
	c := canvas.New(int(w)+16, 12)
	base := float64(c.H) - 3
	for range int(w / 2.5) {
		x, y := between(r, 8, w+8), base-between(r, 0, 2.5)
		l, a := between(r, 3.5, 5.5), between(r, -0.5, 0.5)
		mat := Pick(r, "litter")
		dx, dy := math.Cos(a)*l, math.Sin(a)*l*0.5
		canvas.Tube(c, []canvas.P{{X: x - dx, Y: y - dy, R: 0.6}, {X: x, Y: y, R: 1.4}, {X: x + dx, Y: y + dy, R: 0.6}}, mat, int8(r.IntN(4)))
	}
	return finish(c, float64(c.W)/2, base+1, nil, true)
}
