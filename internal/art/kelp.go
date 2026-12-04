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

// FloodedTree is the trunk of a rainforest tree standing in floodwater, h
// tall from the sand to up out of the water: buttress roots flaring into the
// sand, a few drowned branches, and thin roots trailing down from them.
func FloodedTree(r *rand.Rand, h float64, mat uint8) Sprite {
	lean, wave, phase := between(r, -0.06, 0.06), between(r, 3, 7), between(r, 0, 2*math.Pi)
	rad := max(4, h*between(r, 0.03, 0.04))
	c := canvas.New(int(h)+16, int(h+2*rad)+24)
	rx, ry := float64(c.W)/2, float64(c.H)-4-2*rad
	at := func(t float64) (float64, float64) { // the trunk's middle t of the way up
		return rx + lean*h*t + wave*math.Sin(t*math.Pi*1.3+phase), ry - (h+4)*t
	}
	var trunk []canvas.P
	for t := 0.0; t <= 1; t += 0.04 {
		x, y := at(t)
		swell := 0.35 * math.Max(0, 1-t/0.12) // flaring out toward its foot
		trunk = append(trunk, canvas.P{X: x, Y: y, R: rad * (1 - 0.25*t + swell)})
	}
	canvas.Tube(c, trunk, mat, 0)
	for range 3 + r.IntN(3) { // buttress roots
		side := sign(r)
		x, y := at(between(r, 0.04, 0.1))
		out := between(r, rad*2, h*0.12)
		canvas.Tube(c, canvas.Spline([]canvas.P{{X: x, Y: y, R: rad * 0.5}, {X: x + side*out*0.5, Y: (y+ry)/2 + 1, R: rad * 0.4},
			{X: x + side*out, Y: ry, R: 0.8}}, 1), mat, int8(r.IntN(2)*2-1))
	}
	for range 1 + r.IntN(3) { // drowned branches, with roots trailing down from them
		side := sign(r)
		x, y := at(between(r, 0.3, 0.7))
		branch := leaf(c, x, y, side*between(r, 0.75, 1.2), h*between(r, 0.15, 0.25), -side*between(r, 0.1, 0.45),
			func(t float64) float64 { return rad * 0.45 * (1 - 0.65*t) }, mat, 1)
		fork := branch[len(branch)/2+r.IntN(len(branch)/3)] // a smaller limb forking off it
		leaf(c, fork.X, fork.Y, side*between(r, 0.2, 0.6), h*between(r, 0.06, 0.12), side*between(r, 0, 0.3), line, mat, 1)
		for i := len(branch)/4 + r.IntN(3); i < len(branch); i += 3 + r.IntN(4) {
			p := branch[i]
			long := between(r, 0, 1)
			leaf(c, p.X, p.Y, math.Pi+between(r, -0.1, 0.1), h*(0.03+0.17*long*long), between(r, -0.3, 0.3), line, mat, 2)
		}
	}
	for y := range c.H { // bark: short dark grooves running up the trunk
		for x := range c.W {
			if i := y*c.W + x; c.Depth[i] == 0 && c.Slot[i] > palette.Deep && hashXY(x, y/5) < 0.22 {
				c.Set(x, y, mat, c.Slot[i]-1, 0)
			}
		}
	}
	c.Erase(func(_, y int) bool { return float64(y) > ry }) // its foot goes on down into the sand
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
