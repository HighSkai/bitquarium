package scene

import (
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/HighSkai/bitquarium/internal/art"
	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/tank"
)

// jelly is a jellyfish drifting in the deep: a quick squeeze of the bell
// lifts it, then it sinks slowly until the next one. Jellies stay on their
// own screen.
type jelly struct {
	frames       [2]*ebiten.Image // relaxed, squeezed
	rootX, rootY int
	x, y, vx, vy float64
	t, period    float64 // seconds into the pulse cycle, and its length
	w, top, low  float64
}

func newJellies(seed uint64, t *tank.Tank) []*jelly {
	r := rand.New(rand.NewPCG(seed, 0x1E11^uint64(int64(t.X))))
	n := 2 + r.IntN(2)
	if t.Theme == "deep" {
		n++
	}
	var out []*jelly
	for range n {
		glow := palette.ID([]string{"glow cyan", "glow green"}[r.IntN(2)])
		frames := art.Jelly(r, 6+r.Float64()*6, art.Pick(r, "jelly"), glow)
		j := &jelly{x: r.Float64() * float64(t.W), vx: (r.Float64() - 0.5) * 0.6, t: r.Float64() * 5, period: 4 + r.Float64()*2,
			w: float64(t.W), top: 10, low: float64(t.H) * 0.65}
		j.y = j.top + r.Float64()*(j.low-j.top)
		for i, s := range frames {
			j.frames[i] = ebiten.NewImageFromImage(s.Image(t.Fog(), tank.Murk(t.Theme)*0.8))
			j.rootX, j.rootY = s.RootX, s.RootY
		}
		out = append(out, j)
	}
	return out
}

func (j *jelly) squeezing() bool { return math.Mod(j.t, j.period) < 0.7 }

func (j *jelly) update(dt float64) {
	j.t += dt
	if j.squeezing() {
		j.vy -= 4 * dt
	}
	j.vy = max(-2, min(0.8, j.vy+0.6*dt)) // a slow lift each pulse, sinking gently between
	j.y += j.vy * dt
	if j.y < j.top || j.y > j.low {
		j.y, j.vy = max(j.top, min(j.low, j.y)), -j.vy*0.5
	}
	span := j.w + 20 // drifting off one side brings it back on the other, 10 px past each edge
	j.x = math.Mod(j.x+10+j.vx*dt+span, span) - 10
}

func (j *jelly) draw(screen *ebiten.Image) {
	img := j.frames[0]
	if j.squeezing() {
		img = j.frames[1]
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(math.Floor(j.x)-float64(j.rootX), math.Floor(j.y)-float64(j.rootY))
	screen.DrawImage(img, &op)
}
