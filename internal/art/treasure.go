package art

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Chest returns a sunken treasure chest, closed and with its lid flung open,
// turned to show its left end and seen a little from above like the rest of
// the bed: brass bands, a lock on the front, treasure spilling out of it
// either way. It has lain there a while: settled crooked and sunk into the
// sand, the sand drifted up unevenly along its foot, moss on what faces up,
// its brass gone green and a few barnacles. Both frames are the same size
// with the same root (the near bottom corner, at the sand), and the one
// attach point is the middle of the lid, where the bubbles come out. s
// scales it (1 is about 18 px across); sand is the substrate it lies in, so
// the drift matches.
func Chest(r *rand.Rand, s float64, sand uint8) [2]Sprite {
	wood, band := palette.ID("ship wood"), pick(r, "ochre", "slate") // brass or iron bands, never the treasure's gold
	// brass goes green under the sea, iron goes to rust
	patina := palette.ID("blue-green")
	if band == palette.ID("slate") {
		patina = palette.ID("rust")
	}
	gold, pearl, barnacle := palette.ID("gold"), palette.ID("porcelain"), palette.ID("crackle white")
	moss := pick(r, "moss", "deep moss")
	gems := []uint8{palette.ID("red"), palette.ID("neon blue"), palette.ID("emerald"), palette.ID("violet")}
	A, B := math.Round(7*s), math.Round(11*s)  // end and front lengths
	hb, hl := math.Round(7*s), math.Round(3*s) // body and lid heights
	// how it lies, in radians: turned from the glass, the bed's view from
	// above, and the roll and pitch it settled at, sunk a little past its
	// highest bottom corner
	yaw, view := between(r, 0.55, 0.8), 0.35
	roll, pitch := between(r, 0.04, 0.12)*sign(r), between(r, -0.06, 0.08)
	bury := hb * between(r, 0.1, 0.2)

	W, H := int(2*(A+B))+40, int(2*(hb+hl+A))+40
	cx, by := float64(W)/2, float64(H)*0.65 // where the middle of its footprint meets the sand
	rc, rs, pc, ps := math.Cos(roll), math.Sin(roll), math.Cos(pitch), math.Sin(pitch)
	yc, ys, vc, vs := math.Cos(yaw), math.Sin(yaw), math.Cos(view), math.Sin(view)
	// a back along its end, b right along its front, u up; tilt is where that
	// lands across, back from the glass and up, before sinking
	tilt := func(a, b, u float64) (x, y, z float64) {
		x, y, z = b-B/2, a-A/2, u
		x, z = x*rc+z*rs, z*rc-x*rs
		y, z = y*pc-z*ps, z*pc+y*ps
		return
	}
	lift := math.Inf(-1)
	for _, k := range [4][2]float64{{0, 0}, {A, 0}, {0, B}, {A, B}} {
		_, _, z := tilt(k[0], k[1], 0)
		lift = max(lift, z)
	}
	lift = -lift - bury
	screen := func(x, y, z float64) [2]float64 { return [2]float64{cx + x*yc - y*ys, by - (x*ys+y*yc)*vs - z*vc} }
	proj := func(a, b, u float64) ([2]float64, float64) { // where on the canvas, and how far above the sand
		x, y, z := tilt(a, b, u)
		return screen(x, y, z+lift), z + lift
	}
	pt := func(a, b, u float64) [2]float64 { p, _ := proj(a, b, u); return p }
	flat := func(a, b float64) [2]float64 { x, y, _ := tilt(a, b, 0); return screen(x, y, 0) } // the sand at a, b
	quad := func(c *canvas.Canvas, p [][2]float64, mat uint8, depth int8, slot func(x, y float64) uint8) {
		for y := range c.H {
			for x := range c.W {
				if px, py := float64(x)+0.5, float64(y)+0.5; inside(p, px, py) {
					c.Set(x, y, mat, slot(px, py), depth)
				}
			}
		}
	}
	// surface paints the flat patch o + s·e + t·f (s, t from 0 to 1) wherever
	// it shows above the sand; paint shades each pixel by where on the patch
	// it falls, slot 0 to leave it out
	surface := func(c *canvas.Canvas, o, e, f [3]float64, depth int8, paint func(s, t float64) (uint8, uint8)) {
		p0, z0 := proj(o[0], o[1], o[2])
		p1, z1 := proj(o[0]+e[0], o[1]+e[1], o[2]+e[2])
		p2, z2 := proj(o[0]+f[0], o[1]+f[1], o[2]+f[2])
		ex, ey, fx, fy := p1[0]-p0[0], p1[1]-p0[1], p2[0]-p0[0], p2[1]-p0[1]
		det := ex*fy - ey*fx
		if math.Abs(det) < 1e-6 {
			return // seen edge-on
		}
		for y := range c.H {
			for x := range c.W {
				dx, dy := float64(x)+0.5-p0[0], float64(y)+0.5-p0[1]
				s, t := (dx*fy-dy*fx)/det, (ex*dy-ey*dx)/det
				if s < 0 || s > 1 || t < 0 || t > 1 || z0+s*(z1-z0)+t*(z2-z0) < 0 {
					continue
				}
				if mat, slot := paint(s, t); slot != 0 {
					c.Set(x, y, mat, slot, depth)
				}
			}
		}
	}
	// planks: a darker seam every third pixel up a face, u being how high,
	// and brass bands across it where along crosses one of bands
	plank, seam := 3/vc, 1.1/vc
	planks := func(base uint8, u, along float64, bands ...float64) (uint8, uint8) {
		for _, b := range bands {
			if math.Abs(along-b) < 0.07 {
				return band, base + 1
			}
		}
		if math.Mod(u, plank) > plank-seam {
			return wood, base - 1
		}
		return wood, base
	}
	arch := func(s float64) float64 { return math.Sqrt(max(0, 1-math.Pow(2*s-1, 2))) } // the lid's curve, 0 to 1 to 0 across
	mouth := pt(A/2, B/2, hb)
	root := flat(0, 0)

	spill := r.Uint64() // the same spilled treasure, wear and drift in both frames
	wx := int(spill % 997)
	var foot []int // per column, the lowest pixel of its body: where it goes into the sand
	var out [2]Sprite
	for f := range out {
		c := canvas.New(W, H)
		surface(c, [3]float64{}, [3]float64{A, 0, 0}, [3]float64{0, 0, hb}, 1, func(s, t float64) (uint8, uint8) {
			return planks(palette.Light, t*hb, s, 0.5) // its end
		})
		surface(c, [3]float64{}, [3]float64{0, B, 0}, [3]float64{0, 0, hb}, 1, func(s, t float64) (uint8, uint8) {
			return planks(palette.Base, t*hb, s, 0.15, 0.85) // its front
		})
		if foot == nil {
			foot = make([]int, W)
			for x := range W {
				foot[x] = -1
				for y := range H {
					if c.Filled(x, y) {
						foot[x] = y
					}
				}
			}
		}
		if lock, z := proj(0, B/2, hb-1); z > 2 {
			for dy := range 3 {
				for dx := -1; dx <= 0; dx++ {
					c.Set(int(lock[0])+dx, int(lock[1])+dy, gold, palette.Light+uint8(min(dy, 1)), 3)
				}
			}
			c.Set(int(lock[0])-1, int(lock[1])+1, wood, palette.Outline, 4) // the keyhole
		}

		if f == 0 { // closed: a rounded lid, sitting ajar on the hoard
			up := func(a float64) float64 { return hb + hl*arch(a/A) }
			for a := A; a >= 0; a -= 0.25 { // the vault, back to front so nearer strips cover farther ones
				slot := palette.Highlight
				switch rise := up(a+0.5) - up(a); {
				case rise > 0.5:
					slot = palette.Base // the steep front, facing us
				case rise > 0.2:
					slot = palette.Light
				}
				for b := 0.0; b <= B; b += 0.25 {
					mat := wood
					if math.Abs(b/B-0.15) < 0.07 || math.Abs(b/B-0.85) < 0.07 {
						mat = band
					}
					p := pt(a, b, up(a))
					c.Set(int(p[0]), int(p[1]), mat, slot, 1)
				}
			}
			surface(c, [3]float64{0, 0, hb}, [3]float64{A, 0, 0}, [3]float64{0, 0, hl}, 1, func(s, t float64) (uint8, uint8) {
				if t > arch(s) {
					return 0, 0
				}
				return planks(palette.Light, hb+t*hl, s, 0.5) // the lid's arched end
			})
			for i := 1.0; i < B; i++ { // gold glinting through the gap under the lid
				p := pt(0, i, hb)
				slot := palette.Highlight
				if int(i)%3 == 0 {
					slot = palette.Shade
				}
				c.Set(int(p[0]), int(p[1]), gold, slot, 3)
			}
		} else { // open: the lid thrown back, the heap showing
			lid := [3]float64{1, 0, A + 1} // from the hinge to its far edge, standing up behind
			surface(c, [3]float64{A, 0, hb}, lid, [3]float64{0, B, 0}, 0, func(s, t float64) (uint8, uint8) {
				switch {
				case math.Abs(t-0.15) < 0.07 || math.Abs(t-0.85) < 0.07:
					return wood, palette.Base
				case math.Mod(s*(A+1), plank) > plank-seam:
					return wood, palette.Deep
				}
				return wood, palette.Shade // its inside, in the shadow of the vault
			})
			surface(c, [3]float64{A, 0, hb}, lid, [3]float64{hl, 0, 0}, 1, func(s, t float64) (uint8, uint8) {
				if t > math.Sin(math.Pi*s) {
					return 0, 0
				}
				return planks(palette.Light, s*(A+1), 0) // its arched end
			})
			heap := [][2]float64{pt(0, 0, hb), pt(A, 0, hb), pt(A*0.8, B*0.3, hb+2.5*s), pt(A*0.6, B*0.7, hb+3*s), pt(A, B, hb), pt(0, B, hb)}
			quad(c, heap, gold, 2, func(x, y float64) uint8 {
				switch r.IntN(6) {
				case 0:
					return palette.Highlight
				case 1:
					return palette.Shade
				}
				return palette.Light
			})
			for range 3 + r.IntN(3) { // gems on the heap
				p := pt(between(r, 1, A-1), between(r, 1, B-1), hb+between(r, 0.5, 2))
				g := gems[r.IntN(len(gems))]
				c.Set(int(p[0]), int(p[1]), g, palette.Highlight, 3)
				c.Set(int(p[0])+1, int(p[1]), g, palette.Base, 3)
			}
		}
		// wear: moss in ragged patches on what faces up, stains, green brass
		for y := range c.H {
			for x := range c.W {
				i := y*c.W + x
				m, sl, d := c.Mat[i], c.Slot[i], c.Depth[i]
				h := hashXY(x+wx, y)
				switch {
				case sl == 0:
				case m == band && h < 0.4:
					c.Set(x, y, patina, sl, d)
				case m == wood && sl >= palette.Light && hashXY((x+wx)/3, y/2+500) > 0.7 && h < 0.75:
					c.Set(x, y, moss, sl-1, d)
				case m == wood && h > 0.9 && sl > palette.Deep:
					c.Set(x, y, wood, sl-1, d)
				}
			}
		}
		wr := rand.New(rand.NewPCG(spill, 2))
		for range 3 + int(s) { // barnacles low on its faces
			p, z := proj(0, between(wr, 1, B-1), between(wr, 1, hb*0.6))
			if wr.IntN(2) == 0 {
				p, z = proj(between(wr, 1, A-1), 0, between(wr, 1, hb*0.6))
			}
			if z > 1 {
				c.Set(int(p[0]), int(p[1]), barnacle, palette.Highlight, 4)
				c.Set(int(p[0]), int(p[1])+1, barnacle, palette.Shade, 4)
			}
		}
		canvas.Outline(c)

		// Sand drifted up along its foot, rising and falling like the swell
		// on the water, running out a little past either end and spreading
		// down in front into the bed. As dark as the bed is this far forward,
		// lit along the crest.
		x0, x1 := slices.IndexFunc(foot, func(y int) bool { return y >= 0 }), len(foot)-1
		for foot[x1] < 0 {
			x1--
		}
		dr := rand.New(rand.NewPCG(spill, 3))
		var swell [3][2]float64 // each wave's length and phase
		for i := range swell {
			swell[i] = [2]float64{between(dr, 5, 10) * math.Pow(3, float64(i)), between(dr, 0, 2*math.Pi)}
		}
		run := int(hb * 0.45)
		for x := x0 - run; x <= x1+run; x++ {
			v := 0.0
			for i, w := range swell {
				v += math.Sin(float64(x)/w[0]*2*math.Pi+w[1]) * float64(i+1) / 3 // long swells lead, short ripples ride on them
			}
			taper := max(0, min(1, float64(x-x0+run)/float64(run), float64(x1+run-x)/float64(run)))
			h := hb * (0.22 + 0.09*v) * taper
			if h < 0.5 {
				continue
			}
			ground := float64(foot[max(x0, min(x1, x))])
			top, bottom := ground-h, ground+h*0.7+1
			for y := int(top); y <= int(bottom); y++ {
				k := hashXY(x+wx, y+300)
				slot := palette.Shade
				switch {
				case float64(y) < top+1.5:
					slot = palette.Light // the crest
					if k > 0.6 {
						slot = palette.Base
					}
				case float64(y) < top+1.5+h*0.4 && k < 0.5, Dither(x, y, 0.3):
					slot = palette.Base // the upper slope catching the light, and the bed's own mottling
				}
				switch g := hashXY(x+wx, y+700); { // loose grains, like the bed's
				case g < 0.07 && slot > palette.Deep:
					slot--
				case g > 0.93 && slot < palette.Light:
					slot++
				}
				if float64(y) > bottom-2 && !Dither(x, y, (bottom-float64(y))/2) {
					continue // feathered into the bed
				}
				c.Set(x, y, sand, slot, 6)
			}
		}

		// loose treasure, drawn last so single coins stay bright
		sr := rand.New(rand.NewPCG(spill, 1))
		b1, sag := B*between(sr, 0.2, 0.4), hb*between(sr, 0.4, 0.6)
		for b := 0.0; b <= B*0.45; b += 1.5 { // a string of pearls draped over the front
			if p, z := proj(-0.5, b1+b, hb-0.5-sag*math.Sin(math.Pi*b/(B*0.45))); z > 0 {
				c.Set(int(p[0]), int(p[1]), pearl, palette.Highlight, 7)
			}
		}
		for range int(10 * s) { // coins in the sand around its feet
			a, b := between(sr, -3, A*0.6), between(sr, -2, B+3)
			if a > 0 && b > 0 {
				a = -between(sr, 0, 3) // only in front of the faces, never under the chest
			}
			q := flat(a, b)
			c.Set(int(q[0]), int(q[1]), gold, palette.Highlight, 7)
			c.Set(int(q[0])+1, int(q[1]), gold, palette.Shade, 7)
		}
		g := gems[sr.IntN(len(gems))]
		q := flat(-between(sr, 1, 3), between(sr, 2, B-2))
		c.Set(int(q[0]), int(q[1]), g, palette.Highlight, 7)
		if f == 1 { // last, so both frames share everything drawn before
			for range 4 { // coins tumbling over the rim
				p := pt(-0.5, between(sr, 1, B-1), hb-between(sr, 0, hb*0.8))
				c.Set(int(p[0]), int(p[1]), gold, palette.Highlight, 7)
				c.Set(int(p[0])+1, int(p[1]), gold, palette.Shade, 7)
			}
		}
		out[f] = Sprite{C: c, RootX: int(root[0]), RootY: int(root[1]), Attach: [][2]int{{int(mouth[0]), int(mouth[1])}}}
	}
	// crop both frames to the one box that holds either, so they still line up
	x0, y0, x1, y1 := out[0].C.Bounds()
	a0, b0, a1, b1 := out[1].C.Bounds()
	x0, y0, x1, y1 = min(x0, a0), min(y0, b0), max(x1, a1), max(y1, b1)
	for f := range out {
		out[f].C = out[f].C.Sub(x0, y0, x1, y1)
		out[f].RootX, out[f].RootY = out[f].RootX-x0, out[f].RootY-y0
		out[f].Attach[0] = [2]int{out[f].Attach[0][0] - x0, out[f].Attach[0][1] - y0}
	}
	return out
}
