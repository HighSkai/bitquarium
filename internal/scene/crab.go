package scene

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/HighSkai/bitquarium/internal/art"
	"github.com/HighSkai/bitquarium/internal/tank"
)

// crab is the rare crab: it scuttles sideways along the front of the sand,
// stops for a while, and sets off again, staying on its own screen.
type crab struct {
	frames      [2]*ebiten.Image
	rootX, h    int
	x, dir      float64
	walk, pause float64 // seconds left of each
	step        float64 // leg cycle
	w           float64
	r           *rand.Rand
}

func newCrab(seed uint64, x, w int) *crab {
	c := &crab{x: float64(x), dir: 1, pause: 1, w: float64(w), r: rand.New(rand.NewPCG(seed, 0xC4AB))}
	for i, s := range art.Crab() {
		c.frames[i] = ebiten.NewImageFromImage(s.Image(color.RGBA{}, 0))
		c.rootX, c.h = s.RootX, s.RootY
	}
	return c
}

func (c *crab) update(dt float64) {
	if c.pause > 0 {
		if c.pause -= dt; c.pause <= 0 {
			c.walk = 2 + c.r.Float64()*5
			c.dir = float64(1 - 2*c.r.IntN(2))
		}
		return
	}
	c.x += c.dir * 7 * dt
	if c.x < 12 || c.x > c.w-12 { // the glass or the bezel: turn round
		c.dir = -c.dir
		c.x = max(12, min(c.w-12, c.x))
	}
	c.step += dt * 7
	if c.walk -= dt; c.walk <= 0 {
		c.pause = 1 + c.r.Float64()*5
	}
}

func (c *crab) draw(screen *ebiten.Image, t *tank.Tank) {
	frame := 0
	if c.pause <= 0 {
		frame = int(c.step) % 2
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(math.Floor(c.x)-float64(c.rootX), float64(t.Ground(int(c.x), 0.92)-c.h))
	screen.DrawImage(c.frames[frame], &op)
}
