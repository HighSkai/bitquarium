package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Wreck is a sunken ship about w long, settled into the sand with its bow
// raised: planked hull with a row of portholes, the stern broken open down to
// its ribs, and a snapped mast leaning off the deck. Points along the deck
// are attach points, for whatever grows on it.
func Wreck(r *rand.Rand, w float64, mat uint8) Sprite {
	hullH := w * 0.24
	c := canvas.New(int(w)+24, int(hullH*3.2)+16)
	rx, ry := float64(c.W)/2, float64(c.H)-4
	x0 := rx - w/2
	bow := sign(r)                 // which end the bow is at
	u := func(x float64) float64 { // 0 at the broken stern, 1 at the bow
		if bow > 0 {
			return (x - x0) / w
		}
		return 1 - (x-x0)/w
	}
	deck := func(u float64) float64 { return ry - hullH*(0.75+0.35*u+0.3*u*u*u) }
	keel := func(u float64) float64 { return ry - hullH*1.1*math.Pow(max(0, (u-0.78)/0.22), 2) }
	jag := make([]float64, int(w)+2) // the broken stern's ragged top
	for i := range jag {
		jag[i] = between(r, 0, 1)
	}
	var attach [][2]int
	for x := int(x0); x <= int(x0+w); x++ {
		uu := u(float64(x))
		top, bot := deck(uu), keel(uu)
		if uu < 0.14 { // broken away: lower and ragged
			top += hullH * (0.14 - uu) / 0.14 * (0.4 + 0.5*jag[x-int(x0)])
		}
		for y := int(top); y <= int(bot); y++ {
			v := (float64(y) - deck(uu)) / max(1, bot-deck(uu))
			slot := canvas.Shade(0.6 - 1.6*v)
			if int(float64(y)-deck(uu))%3 == 2 && slot > palette.Deep {
				slot-- // the seams between planks
			}
			c.Set(x, y, mat, slot, 0)
		}
		if uu > 0.2 && uu < 0.9 && x%int(max(6, w/9)) == 0 { // portholes
			py := int(deck(uu) + hullH*0.3)
			for dy := range 2 {
				for dx := range 2 {
					c.Set(x+dx, py+dy, mat, palette.Outline, 1)
				}
			}
		}
		if uu > 0.2 && x%int(max(5, w/7)) == 3 {
			attach = append(attach, [2]int{x, int(top) + 1})
		}
	}
	// the ribs showing where the stern broke away
	for i := range 3 + r.IntN(2) {
		uu := 0.02 + 0.035*float64(i)
		x := x0 + uu*w
		if bow < 0 {
			x = x0 + (1-uu)*w
		}
		canvas.Tube(c, []canvas.P{{X: x, Y: ry, R: 0.8}, {X: x + bow*1.5, Y: (ry + deck(uu)) / 2, R: 0.8}, {X: x + bow, Y: deck(uu), R: 0.6}}, mat, 2)
	}
	// a snapped mast leaning off the deck, with its yard and a trailing line
	mx := x0 + w*0.5
	base := deck(u(mx))
	lean := between(r, 0.15, 0.5) * sign(r)
	tall := hullH * between(r, 1.4, 1.9)
	top := [2]float64{mx + math.Sin(lean)*tall, base - math.Cos(lean)*tall}
	canvas.Tube(c, []canvas.P{{X: mx, Y: base + 2, R: 1.4}, {X: top[0], Y: top[1], R: 1}}, mat, -1)
	yx, yy := mx+math.Sin(lean)*tall*0.7, base-math.Cos(lean)*tall*0.7
	span := hullH * 0.55
	canvas.Tube(c, []canvas.P{{X: yx - math.Cos(lean)*span, Y: yy - math.Sin(lean)*span, R: 0.7}, {X: yx + math.Cos(lean)*span, Y: yy + math.Sin(lean)*span, R: 0.7}}, mat, -1)
	end := yx + math.Cos(lean)*span*float64(sign(r))
	rope := palette.ID("deadwood")
	canvas.Tube(c, canvas.Spline([]canvas.P{{X: end, Y: yy, R: 0.5}, {X: (end + mx) / 2, Y: (yy+base)/2 + 3, R: 0.5}, {X: mx + float64(bow)*6, Y: base, R: 0.5}}, 1), rope, -2)
	c.Erase(func(_, y int) bool { return float64(y) > ry })
	return finish(c, rx, ry, attach, true)
}

// Barrel is a wooden barrel h tall, standing upright, bound with two hoops.
func Barrel(r *rand.Rand, h float64, wood, hoop uint8) Sprite {
	c := canvas.New(int(h*0.8)+6, int(h)+4)
	rx, ry := float64(c.W)/2, float64(c.H)-2
	tilt := between(r, -0.08, 0.08)
	for y := int(ry - h); y <= int(ry); y++ {
		t := (ry - float64(y)) / h
		half := h * 0.32 * (0.82 + 0.18*math.Sin(math.Pi*t))
		mid := rx + tilt*(ry-float64(y))
		for x := int(mid - half); x <= int(mid+half); x++ {
			dx := (float64(x) + 0.5 - mid) / half
			mat, slot := wood, canvas.Shade(-dx*0.8+0.2)
			if math.Abs(t-0.22) < 0.06 || math.Abs(t-0.78) < 0.06 {
				mat = hoop
			}
			if t > 0.95 {
				slot = palette.Light
			}
			c.Set(x, y, mat, slot, 0)
		}
	}
	return finish(c, rx, ry, nil, true)
}

// Anchor is a ship's anchor h tall, lying tipped over and half sunk in the
// sand: shank, stock, ring, and two curved arms ending in flukes.
func Anchor(r *rand.Rand, h float64, mat uint8) Sprite {
	c := canvas.New(int(h*2.6)+12, int(h*2.6)+12)
	rx, ry := float64(c.W)/2, float64(c.H)*0.62
	ang := sign(r) * between(r, 1.0, 1.3) // radians off upright
	rot := func(x, y float64) (float64, float64) {
		s, k := math.Sin(ang), math.Cos(ang)
		return rx + x*k - y*s, ry + x*s + y*k
	}
	tube := func(rad float64, pts ...[2]float64) {
		var ps []canvas.P
		for _, p := range pts {
			x, y := rot(p[0], p[1])
			ps = append(ps, canvas.P{X: x, Y: y, R: rad})
		}
		canvas.Tube(c, canvas.Spline(ps, 1), mat, 0)
	}
	tube(h*0.06, [2]float64{0, 0}, [2]float64{0, -h})                                // shank
	tube(h*0.045, [2]float64{-h * 0.28, -h * 0.85}, [2]float64{h * 0.28, -h * 0.85}) // stock
	var ring [][2]float64
	for i := range 9 {
		a := float64(i) / 8 * 2 * math.Pi
		ring = append(ring, [2]float64{math.Sin(a) * h * 0.07, -h - h*0.07 - math.Cos(a)*h*0.07})
	}
	tube(h*0.03, ring...)
	ra := h * 0.38
	var arm [][2]float64
	for i := range 9 {
		a := math.Pi * (0.12 + 0.76*float64(i)/8)
		arm = append(arm, [2]float64{math.Cos(a) * ra, -ra + math.Sin(a)*ra})
	}
	tube(h*0.05, arm...)
	for _, end := range [][2]float64{arm[0], arm[len(arm)-1]} { // flukes
		dir := math.Copysign(1, end[0])
		tube(h*0.08, end, [2]float64{end[0] + dir*h*0.05, end[1] - h*0.1})
	}
	c.Erase(func(_, y int) bool { return float64(y) > ry+h*0.05 }) // sunk in the sand
	return finish(c, rx, ry+h*0.05, nil, true)
}
