package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Chest returns a sunken treasure chest, closed and with its lid flung open,
// seen corner-on at 45 degrees: a short side to the left, the long front with
// its lock to the right, brass bands, and treasure spilling out of it either
// way. Both frames are the same size with the same root (the front bottom
// corner), and the one attach point is the middle of the opening, where the
// bubbles come out. s scales it (1 is about 18 px across).
func Chest(r *rand.Rand, s float64) [2]Sprite {
	wood, band := palette.ID("ship wood"), pick(r, "gold", "slate")
	gold, pearl := palette.ID("gold"), palette.ID("porcelain")
	gems := []uint8{palette.ID("red"), palette.ID("neon blue"), palette.ID("emerald"), palette.ID("violet")}
	A, B := math.Round(7*s), math.Round(11*s)  // side and front lengths
	hb, hl := math.Round(7*s), math.Round(3*s) // body and lid heights
	W, H := int(A+B)+18, int(hb+hl+(A+B)/2+A+14)
	cx, by := A+9, float64(H)-6
	pt := func(a, b, up float64) [2]float64 { return [2]float64{cx - a + b, by - a/2 - b/2 - up} } // a along the side, b along the front
	quad := func(c *canvas.Canvas, p [][2]float64, mat uint8, depth int8, slot func(x, y float64) uint8) {
		for y := range c.H {
			for x := range c.W {
				if px, py := float64(x)+0.5, float64(y)+0.5; inside(p, px, py) {
					c.Set(x, y, mat, slot(px, py), depth)
				}
			}
		}
	}
	// planks: a darker seam every third row up a face, and brass bands across it
	planks := func(base uint8, h func(x, y float64) float64, u func(x, y float64) float64, bands ...float64) func(x, y float64) uint8 {
		return func(x, y float64) uint8 {
			for _, b := range bands {
				if math.Abs(u(x, y)-b) < 0.07 {
					return 0 // drawn over in brass below
				}
			}
			if int(h(x, y))%3 == 2 {
				return base - 1
			}
			return base
		}
	}
	frontH := func(x, y float64) float64 { return by - (x-cx)*0.5 - y }
	sideH := func(x, y float64) float64 { return by - (cx-x)*0.5 - y }
	frontU := func(x, y float64) float64 { return (x - cx) / B }
	sideU := func(x, y float64) float64 { return (cx - x) / A }
	mouth := pt(A/2, B/2, hb)

	spill := r.Uint64() // the same spilled treasure in both frames
	var out [2]Sprite
	for f := range out {
		c := canvas.New(W, H)
		face := func(p [][2]float64, base uint8, h, u func(x, y float64) float64, bands ...float64) {
			slot := planks(base, h, u, bands...)
			quad(c, p, wood, 1, func(x, y float64) uint8 {
				if s := slot(x, y); s != 0 {
					return s
				}
				c.Set(int(x), int(y), band, base+1, 2)
				return base
			})
		}
		face([][2]float64{pt(0, 0, 0), pt(A, 0, 0), pt(A, 0, hb), pt(0, 0, hb)}, palette.Light, sideH, sideU, 0.5)
		face([][2]float64{pt(0, 0, 0), pt(0, B, 0), pt(0, B, hb), pt(0, 0, hb)}, palette.Base, frontH, frontU, 0.15, 0.85)
		lock := pt(0, B/2, hb-1)
		for dy := range 3 {
			for dx := -1; dx <= 0; dx++ {
				c.Set(int(lock[0])+dx, int(lock[1])+dy, gold, palette.Light+uint8(min(dy, 1)), 3)
			}
		}
		c.Set(int(lock[0])-1, int(lock[1])+1, wood, palette.Outline, 4) // the keyhole

		if f == 0 { // closed: a rounded lid, sitting ajar on the hoard
			up := func(a float64) float64 { return hb + hl*math.Sqrt(max(0, 1-math.Pow(2*a/A-1, 2))) }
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
			end := [][2]float64{pt(A, 0, hb), pt(0, 0, hb)} // the lid's arched end, over the side
			for a := 0.0; a <= A; a += 0.5 {
				end = append(end, pt(a, 0, up(a)))
			}
			face(end, palette.Light, sideH, sideU, 0.5)
			for i := 1.0; i < B; i++ { // gold glinting through the gap under the lid
				p := pt(0, i, hb)
				slot := palette.Highlight
				if int(i)%3 == 0 {
					slot = palette.Shade
				}
				c.Set(int(p[0]), int(p[1]), gold, slot, 3)
			}
		} else { // open: the lid thrown back, the heap showing
			end := [][2]float64{pt(A, 0, hb), pt(A+1, 0, hb+A+1)} // the lid's arched end, now standing up behind
			for t := 0.0; t <= 1; t += 0.1 {
				end = append(end, pt(A+1-t+hl*math.Sin(math.Pi*t), 0, hb+(A+1)*(1-t)))
			}
			face(end, palette.Light, sideH, sideU)
			back := [][2]float64{pt(A, 0, hb), pt(A, B, hb), pt(A+1, B, hb+A+1), pt(A+1, 0, hb+A+1)}
			quad(c, back, wood, 0, func(x, y float64) uint8 {
				if math.Abs(frontU(x, y)-0.15) < 0.07 || math.Abs(frontU(x, y)-0.85) < 0.07 {
					return palette.Base
				}
				return palette.Shade - uint8(int(y)%3/2)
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
		canvas.Outline(c)

		// loose treasure, drawn after the outline so single coins stay bright
		sr := rand.New(rand.NewPCG(spill, 1))
		b1, sag := B*between(sr, 0.2, 0.4), hb*between(sr, 0.4, 0.6)
		for b := 0.0; b <= B*0.45; b += 1.5 { // a string of pearls draped over the front
			p := pt(-0.5, b1+b, hb-0.5-sag*math.Sin(math.Pi*b/(B*0.45)))
			c.Set(int(p[0]), int(p[1]), pearl, palette.Highlight, 5)
		}
		for range int(10 * s) { // coins in the sand around its feet
			a, b := between(sr, -3, A*0.6), between(sr, -2, B+3)
			if a > 0 && b > 0 {
				a = -between(sr, 0, 3) // only in front of the faces, never under the chest
			}
			q := pt(a, b, 0)
			c.Set(int(q[0]), int(q[1]), gold, palette.Highlight, 5)
			c.Set(int(q[0])+1, int(q[1]), gold, palette.Shade, 5)
		}
		g := gems[sr.IntN(len(gems))]
		q := pt(-between(sr, 1, 3), between(sr, 2, B-2), 0)
		c.Set(int(q[0]), int(q[1]), g, palette.Highlight, 5)
		if f == 1 { // last, so both frames share everything drawn before
			for range 4 { // coins tumbling over the rim
				p := pt(-0.5, between(sr, 1, B-1), hb-between(sr, 0, hb*0.8))
				c.Set(int(p[0]), int(p[1]), gold, palette.Highlight, 5)
				c.Set(int(p[0])+1, int(p[1]), gold, palette.Shade, 5)
			}
		}
		out[f] = Sprite{C: c, RootX: int(cx), RootY: int(by), Attach: [][2]int{{int(mouth[0]), int(mouth[1])}}}
	}
	return out
}
