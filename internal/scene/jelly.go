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
	beat, rest   []*ebiten.Image // one bell beat; the slack bell drifting
	halo         *ebiten.Image
	rootX, rootY int
	haloX, haloY int
	sway         float64 // seconds into the slack bell's slow ripple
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
		glow := palette.ID([]string{"glow cyan", "glow green", "glow pink", "glow violet"}[r.IntN(4)])
		look := art.Jelly(r, 10+r.Float64()*7, art.Pick(r, "jelly"), glow)
		j := &jelly{r: r, x: r.Float64() * float64(t.W), t: r.Float64(), period: 1.6 + r.Float64(),
			w: float64(t.W), top: 10, low: float64(t.H) * 0.65}
		j.y = j.top + r.Float64()*(j.low-j.top)
		j.drift = (0.4 + r.Float64()*0.8) * float64(sign(r))
		j.goal = j.y // so its first update starts a swim
		img := func(s art.Sprite) *ebiten.Image {
			return ebiten.NewImageFromImage(s.Image(t.Fog(), tank.Murk(t.Theme)*0.8))
		}
		for _, s := range look.Beat {
			j.beat = append(j.beat, img(s))
		}
		for _, s := range look.Rest {
			j.rest = append(j.rest, img(s))
		}
		j.rootX, j.rootY = look.Beat[0].RootX, look.Beat[0].RootY
		j.halo, j.haloX, j.haloY = img(look.Halo), look.Halo.RootX, look.Halo.RootY
		out = append(out, j)
	}
	return out
}

const squeeze = 0.45 // seconds a bell beat squeezes for; it opens again slowly

func (j *jelly) squeezing() bool { return j.swimming && j.t < squeeze }

// pose is the frame to show and how tight the bell is, 0 slack … 1 squeezed.
func (j *jelly) pose() (*ebiten.Image, float64) {
	if !j.swimming {
		return j.rest[int(j.sway/0.5)%len(j.rest)], 0
	}
	if j.t < squeeze {
		u := j.t / squeeze
		return j.beat[min(3, int(u*4))], math.Sin(math.Pi / 2 * u)
	}
	u := (j.t - squeeze) / (j.period - squeeze)
	return j.beat[4+min(3, int(u*4))], math.Cos(math.Pi / 2 * u)
}

func (j *jelly) update(dt float64) {
	j.t = math.Mod(j.t+dt, j.period)
	j.sway += dt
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

// draw lays the jelly's light on the water, brightest as its bell squeezes,
// then the jelly itself.
func (j *jelly) draw(screen *ebiten.Image) {
	img, s := j.pose()
	x, y := math.Floor(j.x), math.Floor(j.y)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(x-float64(j.haloX), y-float64(j.haloY))
	op.Blend = ebiten.BlendLighter
	op.ColorScale.ScaleAlpha(float32(0.55 + 0.45*s + 0.06*math.Sin(j.sway*1.3)))
	screen.DrawImage(j.halo, &op)
	op = ebiten.DrawImageOptions{}
	op.GeoM.Translate(x-float64(j.rootX), y-float64(j.rootY))
	screen.DrawImage(img, &op)
}
