package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Wreck is a sunken ship about w long, settled into the sand with its bow
// raised. Its hull is planked strake by strake, with a rub rail, brass
// portholes and copper sheathing gone green below the waterline; moss
// streaks down its side, and it is holed here and there and crusted with
// barnacles. The stern has broken away to jagged plank ends over the dark
// inside, where the ribs show. On deck: a broken railing, a little deckhouse,
// the bowsprit, and a snapped mast leaning off it with its yard, shrouds and
// a torn sail. Sand has heaped up along its foot in uneven drifts, in sand,
// the substrate's material. Points along the deck are attach points, for
// whatever grows on it.
func Wreck(r *rand.Rand, w float64, mat, sand uint8) Sprite {
	hullH := w * 0.24
	c := canvas.New(int(w*1.5)+24, int(hullH*3.2)+16)
	rx, ry := float64(c.W)/2, float64(c.H)-4
	x0 := rx - w/2
	bow := sign(r)                 // which end the bow is at
	u := func(x float64) float64 { // 0 at the broken stern, 1 at the bow
		if bow > 0 {
			return (x - x0) / w
		}
		return 1 - (x-x0)/w
	}
	xAt := func(uu float64) float64 {
		if bow > 0 {
			return x0 + uu*w
		}
		return x0 + (1-uu)*w
	}
	deck := func(u float64) float64 { return ry - hullH*(0.75+0.35*u+0.3*u*u*u) }
	keel := func(u float64) float64 { return ry - hullH*1.1*math.Pow(max(0, (u-0.78)/0.22), 2) }
	moss, patina := pick(r, "moss", "deep moss"), palette.ID("blue-green")
	brass, copper, barnacle := palette.ID("ochre"), palette.ID("copper"), palette.ID("crackle white")
	rope := palette.ID("deadwood")

	// The broken stern: its deck has fallen in to a ragged edge, and each
	// strake of planking ends somewhere short of it, so the dark inside and its
	// ribs show through.
	const broken = 0.17
	ph := max(2, math.Round(hullH/11)) // how wide a plank is
	strakes := int(hullH*1.5/ph) + 2
	ends := make([]float64, strakes)
	for k := range ends {
		ends[k] = broken * between(r, 0.15, 1) * (1 - 0.5*float64(k)/float64(strakes))
	}
	jag := make([]float64, int(w)/3+2) // in plank-wide teeth
	for i := range jag {
		jag[i] = between(r, 0, 1)
	}
	edge := func(uu float64, x int) float64 { // the top of the hull: the deck, or its ragged broken edge
		t := max(0, broken-uu) / broken
		return deck(uu) + hullH*0.75*math.Pow(t, 0.8)*(0.55+0.45*jag[min(max(x-int(x0), 0)/3, len(jag)-1)])
	}
	plank := int(max(9, hullH*0.3)) // how long a plank runs before the next butts against it

	var attach [][2]int
	for x := int(x0); x <= int(x0+w); x++ {
		uu := u(float64(x) + 0.5)
		top, bot := edge(uu, x), min(keel(uu), ry)
		for y := int(top); y <= int(bot); y++ {
			d := float64(y) - deck(uu) // strakes follow the deck's line even where it's broken
			k := min(int(d/ph), strakes-1)
			v := d / max(1, ry-deck(uu)) // 0 at the deck, 1 at the sand
			if uu < ends[k] {            // the planking is gone here: the inside of the hull
				slot := palette.Deep
				if math.Mod(d, ph) < 1 {
					slot = palette.Outline
				}
				c.Set(x, y, mat, slot, -1)
				continue
			}
			slot := canvas.Shade(0.4 - 1.5*v)
			switch {
			case y == int(top):
				slot = palette.Highlight // the gunwale
			case k == 1:
				slot = palette.Light // the rub rail
			case k == 2 && math.Mod(d, ph) < 1:
				slot = palette.Deep // its shadow
			case math.Mod(d, ph) < 1, (x+k*7)%plank == 0:
				slot = max(palette.Deep, slot-1) // seams between planks and where their ends butt
			case hashXY(k, 31) > 0.85 && slot < palette.Light:
				slot++ // a plank a shade fresher than its neighbors
			}
			m := mat
			if v > 0.62 { // copper sheathing, mostly gone green
				m, slot = patina, min(slot, palette.Base)
				if hashXY(x/3, y/2+11) < 0.15 {
					m = copper
				}
			}
			c.Set(x, y, m, slot, 1)
		}
		if uu > 0.2 && x%int(max(5, w/7)) == 3 {
			attach = append(attach, [2]int{x, int(top) + 1})
		}
	}

	// the ribs, showing where the planks are gone, one or two poking up past the broken edge
	for x := xAt(0.03); u(x) < broken; x += bow * max(6, hullH*0.12) {
		uu := u(x)
		stick := 0.0
		if r.IntN(3) == 0 {
			stick = hullH * between(r, 0.03, 0.08)
		}
		top := edge(uu, int(x)) - stick
		for y := int(top); y <= int(ry); y++ {
			bend := 1.2 * math.Sin(math.Pi*(ry-float64(y))/max(1, ry-top)) // a frame curves with the hull
			c.Set(int(x+bow*bend), y, mat, palette.Base, 0)
			c.Set(int(x+bow*(bend+1)), y, mat, palette.Shade, 0)
		}
	}

	// portholes along the strake under the rub rail
	py := 2.5 * ph
	pr := max(1.5, math.Round(hullH*0.035))
	for x := xAt(0.22); u(x) < 0.9; x += bow * max(9, w/10) {
		cy := deck(u(x)) + py + pr
		for dy := -pr; dy <= pr; dy++ {
			for dx := -pr; dx <= pr; dx++ {
				switch dd := math.Hypot(dx, dy); {
				case dd > pr+0.3:
				case dd > pr-1:
					m := brass
					if hashXY(int(x+dx), int(cy+dy)) < 0.4 {
						m = patina
					}
					c.Set(int(x+dx), int(cy+dy), m, palette.Light, 2)
				default:
					c.Set(int(x+dx), int(cy+dy), mat, palette.Outline, 2)
				}
			}
		}
	}

	// wear: holes stove in, moss streaking down from the deck, barnacles low down
	for range 1 + r.IntN(3) {
		hu, hv := between(r, 0.3, 0.8), between(r, 0.35, 0.6)
		hx := xAt(hu)
		hy := deck(hu) + hv*(ry-deck(hu))
		rr := hullH * between(r, 0.06, 0.1)
		for dy := -rr * 1.3; dy <= rr*1.3; dy++ {
			for dx := -rr * 1.3; dx <= rr*1.3; dx++ {
				x, y := int(hx+dx), int(hy+dy)
				edge := rr * (0.75 + 0.5*hashXY(x, y+77))
				if dd := math.Hypot(dx, dy*1.2); dd < edge && c.Filled(x, y) {
					slot := palette.Outline
					if dd > edge-1.2 {
						slot = palette.Light // splintered plank ends round the hole
					}
					c.Set(x, y, mat, slot, 2)
				}
			}
		}
	}
	for range int(w / 9) {
		x := int(between(r, x0, x0+w))
		top := deck(u(float64(x)))
		for y := int(top) + 1; float64(y) < top+hullH*between(r, 0.1, 0.45); y++ {
			if c.Filled(x, y) && hashXY(x, y+5) < 0.85 {
				c.Set(x, y, moss, canvas.Shade(0.3-(float64(y)-top)/hullH), 2)
			}
		}
	}
	for range int(w / 6) {
		x := int(between(r, x0, x0+w))
		y := int(ry - between(r, 1, hullH*0.3))
		if c.Filled(x, y) {
			c.Set(x, y, barnacle, palette.Highlight, 3)
		}
	}

	// the railing: posts and a rail, broken away in places and gone at the stern
	railH := max(3, math.Round(hullH*0.09))
	for x := int(x0); x <= int(x0+w); x++ {
		uu := u(float64(x) + 0.5)
		if uu < broken+0.02 || hashXY(x/7, 9) < 0.25 { // gone at the stern, and in a few stretches
			continue
		}
		top := deck(uu)
		c.Set(x, int(top-railH), mat, palette.Light, 0)
		if x%5 == 0 {
			for y := int(top - railH + 1); y < int(top); y++ {
				c.Set(x, y, mat, palette.Base, 0)
			}
		}
	}

	// a little deckhouse aft of the mast
	hx0, hx1 := xAt(0.27), xAt(0.39)
	if hx0 > hx1 {
		hx0, hx1 = hx1, hx0
	}
	dh := hullH * 0.3
	door := (hx0 + hx1) / 2
	for x := int(hx0); x <= int(hx1); x++ {
		top := deck(u(float64(x)))
		for y := int(top - dh); y < int(top); y++ {
			slot := palette.Base
			switch {
			case y == int(top-dh):
				slot = palette.Highlight // the roof
			case x%2 == 0:
				slot = palette.Shade // its boards
			}
			if math.Abs(float64(x)-door) < dh*0.18 && float64(y) > top-dh*0.7 {
				slot = palette.Outline // the doorway
			}
			c.Set(x, y, mat, slot, -1)
		}
	}

	// the bowsprit, reaching forward and up off the bow
	bx, byy := xAt(0.98), deck(0.98)
	sprit := hullH * between(r, 0.7, 0.95)
	canvas.Tube(c, []canvas.P{{X: bx, Y: byy + 1, R: 1.3}, {X: bx + bow*math.Cos(0.45)*sprit, Y: byy - math.Sin(0.45)*sprit, R: 0.7}}, mat, 1)

	// a snapped mast leaning off the deck, with its yard, shrouds and a trailing line
	mx := x0 + w*0.5
	base := deck(u(mx))
	lean := between(r, 0.15, 0.5) * sign(r)
	tall := hullH * between(r, 1.4, 1.9)
	top := [2]float64{mx + math.Sin(lean)*tall, base - math.Cos(lean)*tall}
	canvas.Tube(c, []canvas.P{{X: mx, Y: base + 2, R: 1.4}, {X: top[0], Y: top[1], R: 1}}, mat, -1)
	yx, yy := mx+math.Sin(lean)*tall*0.7, base-math.Cos(lean)*tall*0.7
	span := hullH * 0.55
	ya := [2]float64{yx - math.Cos(lean)*span, yy - math.Sin(lean)*span}
	yb := [2]float64{yx + math.Cos(lean)*span, yy + math.Sin(lean)*span}
	canvas.Tube(c, []canvas.P{{X: ya[0], Y: ya[1], R: 0.7}, {X: yb[0], Y: yb[1], R: 0.7}}, mat, -1)
	for _, side := range []float64{-1, 1} { // shrouds, one of them maybe snapped short
		reach := 1.0
		if r.IntN(3) == 0 {
			reach = between(r, 0.3, 0.6)
		}
		from := [2]float64{mx + math.Sin(lean)*tall*0.8, base - math.Cos(lean)*tall*0.8}
		to := [2]float64{mx + side*hullH*0.55, deck(u(mx + side*hullH*0.55))}
		canvas.Tube(c, []canvas.P{{X: from[0], Y: from[1], R: 0.45}, {X: from[0] + (to[0]-from[0])*reach, Y: from[1] + (to[1]-from[1])*reach, R: 0.45}}, rope, -2)
	}
	if r.IntN(3) > 0 { // what's left of the sail, hanging in tatters from the yard
		sail := pick(r, "crackle white", "pumice")
		t0, t1 := 0.0, between(r, 0.4, 0.85)
		if r.IntN(2) == 0 {
			t0, t1 = 1-t1, 1.0
		}
		drop := hullH * between(r, 0.35, 0.6)
		for t := t0; t <= t1; t += 0.5 / span {
			px, py := ya[0]+(yb[0]-ya[0])*t, ya[1]+(yb[1]-ya[1])*t
			x := int(px)
			hang := drop * (0.55 + 0.45*math.Sin(math.Pi*(t-t0)/(t1-t0))) * (0.75 + 0.25*hashXY(x, 3))
			for y := int(py) + 1; float64(y) < py+hang; y++ {
				if hashXY(x, y) < 0.1 {
					continue // holes worn through
				}
				slot := palette.Light
				if x%3 == 0 {
					slot = palette.Base // folds
				}
				c.Set(x, y, sail, slot, -3)
			}
		}
	}
	end := yx + math.Cos(lean)*span*float64(sign(r))
	canvas.Tube(c, canvas.Spline([]canvas.P{{X: end, Y: yy, R: 0.5}, {X: (end + mx) / 2, Y: (yy+base)/2 + 3, R: 0.5}, {X: mx + float64(bow)*6, Y: base, R: 0.5}}, 1), rope, -2)
	c.Erase(func(_, y int) bool { return float64(y) > ry })
	canvas.Despeckle(c)
	canvas.Outline(c)

	// Sand heaped along its foot, rising and falling like the swell on the
	// water and running out a little past either end, worn down to nothing
	// here and there. Drawn after the outline, so it melts into the sand bed.
	var swell [3][2]float64 // each wave's length and phase
	for i := range swell {
		swell[i] = [2]float64{between(r, 8, 16) * math.Pow(3, float64(i)), between(r, 0, 2*math.Pi)}
	}
	for x := int(x0 - w*0.12); x <= int(x0+w*1.12); x++ {
		v := 0.0
		for i, s := range swell {
			v += math.Sin(float64(x)/s[0]*2*math.Pi+s[1]) * float64(i+1) / 3 // long swells lead, short ripples ride on them
		}
		uu := u(float64(x) + 0.5)
		taper := max(0, min(1, (uu+0.12)/0.12, (1.12-uu)/0.12))
		h := hullH * (0.06 + 0.035*v) * taper
		for y := int(ry - h); y <= int(ry) && h > 0.5; y++ {
			slot := palette.Base // as light as the sand bed is this far back, lit along its top
			switch k := hashXY(x, y+40); {
			case float64(y) < ry-h+1.5 && k < 0.6, k < 0.08:
				slot = palette.Light
			case k > 0.8:
				slot = palette.Shade
			}
			c.Set(x, y, sand, slot, 5)
		}
	}
	return finish(c, rx, ry, attach, false)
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
