package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Cloud is a small puffy cloud about w wide and no taller than maxH: a row of
// overlapping puffs on a flat base, lit from above.
func Cloud(r *rand.Rand, w float64, maxH int) Sprite {
	h := min(w*0.4, float64(maxH))
	c := canvas.New(int(w)+6, int(h)+4)
	mat := palette.ID("cloud")
	base := float64(c.H) - 2
	n := 3 + r.IntN(3)
	for i := range n {
		u := (float64(i) + 0.5) / float64(n)
		rad := h * (0.5 + 0.5*math.Sin(math.Pi*u)) * between(r, 0.8, 1)
		cx, cy := 3+w*u, base-rad*0.55
		for y := range c.H {
			for x := range c.W {
				dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
				if dx*dx+dy*dy < rad*rad && float64(y) <= base {
					c.Set(x, y, mat, canvas.Shade(-dy/rad*0.9+0.3), 0)
				}
			}
		}
	}
	return finish(c, 3, base, nil, false)
}
