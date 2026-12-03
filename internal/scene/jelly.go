package scene

import (
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/HighSkai/bitquarium/internal/art"
	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/tank"
)

// jelly is a jellyfish in the deep, swimming the way a moon jelly does: a
// bout of bell beats carries it up and a little to one side, each beat a
// push it glides on from; then it rests, bell slack, and sinks until it
// swims again. Jellies stay on their own screen, turning back at its edges.
type jelly struct {
	frames       [2]*ebiten.Image // relaxed, squeezed
	rootX, rootY int
	r            *rand.Rand
	x, y, vx, vy float64
	drift        float64 // the slow current it rides sideways, px/s
	swimming     bool
	goal         float64 // the height a swim rises to, or a rest sinks to
	tilt         float64 // radians off straight up that it swims
	t, period    float64 // seconds into the beat, and how long a beat is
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
		j := &jelly{r: r, x: r.Float64() * float64(t.W), t: r.Float64(), period: 1.6 + r.Float64(),
			w: float64(t.W), top: 10, low: float64(t.H) * 0.65}
		j.y = j.top + r.Float64()*(j.low-j.top)
		j.drift = (0.4 + r.Float64()*0.8) * float64(sign(r))
		j.goal = j.y // so its first update starts a swim
		for i, s := range frames {
			j.frames[i] = ebiten.NewImageFromImage(s.Image(t.Fog(), tank.Murk(t.Theme)*0.8))
			j.rootX, j.rootY = s.RootX, s.RootY
		}
		out = append(out, j)
	}
	return out
}

func (j *jelly) squeezing() bool { return j.swimming && j.t < 0.45 }

func (j *jelly) update(dt float64) {
	j.t = math.Mod(j.t+dt, j.period)
	switch {
	case j.swimming && j.y <= j.goal: // risen far enough: rest and sink a while
		j.swimming, j.goal = false, min(j.low, j.y+30+j.r.Float64()*70)
	case !j.swimming && j.y >= j.goal: // sunk far enough: swim up again, leaning a new way
		j.swimming, j.goal = true, max(j.top, j.y-40-j.r.Float64()*90)
		j.tilt = (j.r.Float64() - 0.5) * 1.4
		if j.x < 40 || j.x > j.w-40 {
			j.tilt = math.Copysign(j.tilt, j.w/2-j.x) // away from the edge
		}
	}
	if j.squeezing() {
		j.vx += math.Sin(j.tilt) * 30 * dt
		j.vy -= math.Cos(j.tilt) * 30 * dt
	}
	drag := math.Exp(-1.5 * dt) // the water slows it to a glide between beats
	j.vx *= drag
	j.vy = j.vy*drag + 2.5*dt // and it sinks when it isn't beating
	j.x += (j.vx + j.drift) * dt
	if j.x < 0 || j.x > j.w {
		j.x, j.vx, j.tilt, j.drift = max(0, min(j.w, j.x)), -j.vx, -j.tilt, -j.drift
	}
	j.y = max(j.top, min(j.low, j.y+j.vy*dt))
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
