// Package sim moves the fish. It works in world coordinates (x in canvas
// pixels across every screen, depth from 0 at the surface to 1 on the sand),
// knows nothing about screens, and is deterministic: every pane that steps
// the same world the same number of ticks gets the same fish.
package sim

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/HighSkai/bitquarium/internal/art"
)

const (
	TPS    = 60
	dt     = 1.0 / TPS
	depth  = 200.0 // pixels per unit of depth, for steering; screens differ a little, which doesn't matter
	margin = 12.0  // fish keep this far from the side glass
)

// Group is fish of one species that share a look and a layer. Schooling
// species follow the first fish; the rest go their own way.
type Group struct {
	Genome      art.Genome
	Layer       int // 0 back, 1 middle, 2 front: where it swims among the plants
	First, Size int // its fish are Fish[First : First+Size]; the first one leads
}

type Fish struct {
	X, D    float64 // world x in pixels; depth 0 surface … 1 sand
	VX, VD  float64 // pixels per second
	Facing  float64 // +1 right, −1 left
	Turning int     // ticks left in a turn; the turn frame shows meanwhile
	Phase   float64 // tail-wag cycles
	tx, td  float64 // where it is heading
	wait    int     // ticks until it picks somewhere new
	ox, od  float64 // its spot in the school, behind and beside the leader
	hx      float64 // home, for fish that stay near one place
	solo    int     // ticks a school fish has left to wander on its own
	hungry  bool    // it was after food last tick
	r       *rand.Rand
}

// Flake is a bit of fish food, sinking until a fish eats it.
type Flake struct {
	X, D float64 // world x; depth as a fish in the middle layer sees it, 1 on the sand
	Kind int     // which color and size, 0–3
	rest int     // ticks it has lain on the sand
}

type World struct {
	W      float64
	Speed  float64
	Groups []Group
	Fish   []Fish
	Food   []Flake
	Tick   int64
}

// Feed drops a pinch of food at world x, depth d: a few flakes, scattered a
// little. Every pane must feed at the same tick to stay in step.
func (w *World) Feed(x, d float64) {
	r := rand.New(rand.NewPCG(uint64(w.Tick), math.Float64bits(x)^math.Float64bits(d)))
	for range 2 + r.IntN(3) {
		w.Food = append(w.Food, Flake{
			X: clamp(x+r.Float64()*8-4, margin+6, w.W-margin-6), D: clamp(d+r.Float64()*0.04-0.02, 0, 1), Kind: r.IntN(4)})
	}
}

// Where a flake shows on screen and where a fish does at the same depth
// differ by layer (the sand is nearer the glass in front) and by the fish's
// height. These rows of a 270-row pane, with tank.LayerZ, find the depth at
// which a fish looks level with a flake; real screens are close enough.
const top0 = 24.0 // the first row under the waterline

var floor0 = [3]float64{232.7, 245.7, 257.0} // the sand under each layer

// level is the depth at which a fish of g looks level with a flake at depth d.
func level(d float64, g *Group) float64 {
	hh := g.Genome.H / 2
	return clamp((top0+d*(floor0[1]-top0)-top0-hh)/(floor0[g.Layer]-2*hh-top0), 0, 1)
}

// PerScreen is how many fish a screen gets for the Fish setting.
func PerScreen(setting string) int {
	switch setting {
	case "few":
		return 5
	case "lots":
		return 20
	}
	return 10
}

// New stocks a tank w pixels wide spread over screens monitors, the way a
// fishkeeper would: a centerpiece, then a few each of many species rather
// than one big school. A school only turns up in some tanks, and a rare big
// fish in fewer. On a reef, the clownfish live at anemone (world x).
func New(seed uint64, theme string, w float64, screens, perScreen int, speed, anemone float64) *World {
	r := rand.New(rand.NewPCG(seed, 0xF15F))
	world := &World{W: w, Speed: speed}
	budget := perScreen * screens
	cast := art.Cast(theme)
	used := map[*art.Species]bool{}

	// add puts n fish of s in layer, at x (or anywhere, if x < 0). Schools start
	// together; anyone else starts scattered.
	add := func(s *art.Species, n, layer int, x float64) {
		if n <= 0 {
			return
		}
		used[s] = true
		g := Group{Genome: art.NewGenome(r, s), Layer: layer, First: len(world.Fish), Size: n}
		x0 := x
		if x0 < 0 {
			x0 = margin + r.Float64()*(w-2*margin)
		}
		d := s.Zone[0] + r.Float64()*(s.Zone[1]-s.Zone[0])
		for i := range n {
			f := Fish{X: x0, D: d, Facing: 1, hx: x0, r: rand.New(rand.NewPCG(seed, uint64(len(world.Fish))))}
			if r.IntN(2) == 0 {
				f.Facing = -1
			}
			switch {
			case i == 0:
			case s.School:
				f.ox, f.od = 6+r.Float64()*float64(10+3*n), (r.Float64()-0.5)*0.24
				f.X = clamp(x0-f.Facing*f.ox, margin, w-margin)
				f.D = clamp(d+f.od, 0, 1)
			case x < 0:
				f.X = margin + r.Float64()*(w-2*margin)
				f.D = s.Zone[0] + r.Float64()*(s.Zone[1]-s.Zone[0])
				f.hx = f.X
			}
			world.Fish = append(world.Fish, f)
		}
		world.Groups = append(world.Groups, g)
		budget -= n
	}
	layerOf := func(s *art.Species) int {
		if s.Bottom || s.Glass {
			return 2
		}
		return []int{0, 1, 1, 2}[r.IntN(4)]
	}

	if theme == "reef" {
		add(art.Reef[0], 2, 1, anemone) // the clownfish: a pair, always, at home in the anemone
	}
	var stars []*art.Species
	for _, s := range cast {
		if s.Star {
			stars = append(stars, s)
		}
	}
	star := stars[r.IntN(len(stars))]
	add(star, min(star.Group[1], max(1, budget/4)), 1+r.IntN(2), -1)

	// sometimes, one real school
	if budget >= 8 && r.IntN(10) < 4 {
		var schoolers []*art.Species
		for _, s := range cast {
			if s.School {
				schoolers = append(schoolers, s)
			}
		}
		s := schoolers[r.IntN(len(schoolers))]
		add(s, min(budget/2, s.Group[0]+r.IntN(s.Group[1]-s.Group[0]+1)), layerOf(s), -1)
	}

	// everyone else: a few each of as many species as the budget allows
	var pool []*art.Species
	for _, s := range cast {
		if !s.Rare && !used[s] {
			pool = append(pool, s)
		}
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for i := 0; budget > 0 && len(pool) > 0; i++ {
		s := pool[i%len(pool)]
		n := min(budget, 1+r.IntN(min(s.Group[1], 3)))
		add(s, n, layerOf(s), -1)
	}

	// and in about a third of tanks, one of the big rare fish, on top of the count
	if r.IntN(10) < 3 {
		var rare []*art.Species
		for _, s := range cast {
			if s.Rare {
				rare = append(rare, s)
			}
		}
		s := rare[r.IntN(len(rare))]
		add(s, 1, layerOf(s), -1)
	}
	return world
}

// Step advances the world one tick.
func (w *World) Step() {
	for i := 0; i < len(w.Food); i++ { // food sinks, and soon goes into the sand if no one eats it
		fl := &w.Food[i]
		if fl.D = min(1, fl.D+0.025*w.Speed*dt); fl.D == 1 {
			if fl.rest++; fl.rest > 40*TPS {
				w.Food = slices.Delete(w.Food, i, i+1)
				i--
			}
		}
	}
	for gi := range w.Groups {
		g := &w.Groups[gi]
		s := g.Genome.Species
		cruise := s.Speed * w.Speed
		lead := &w.Fish[g.First]
		for i := g.First; i < g.First+g.Size; i++ {
			f := &w.Fish[i]
			follow := s.School && i != g.First && f.solo == 0
			meal := -1 // the flake it's after, if there's food
			for k, fl := range w.Food {
				if meal < 0 || math.Hypot(fl.X-f.X, (level(fl.D, g)-f.D)*depth) < math.Hypot(w.Food[meal].X-f.X, (level(w.Food[meal].D, g)-f.D)*depth) {
					meal = k
				}
			}
			switch {
			case meal >= 0: // dash for the nearest flake, mouth first
				fl := w.Food[meal]
				side := 1.0
				if fl.X < f.X {
					side = -1
				}
				f.tx, f.td, f.hungry = clamp(fl.X-side*g.Genome.L*0.4, margin, w.W-margin), level(fl.D, g), true
			case !follow:
				if f.hungry { // all gone: back to its own business
					f.hungry, f.wait = false, 0
				}
				f.choose(s, w.W)
				if f.solo > 0 {
					f.solo--
				}
			}
			if follow && meal < 0 { // hold a loose spot behind the leader
				f.hungry = false
				f.tx = clamp(lead.X-lead.Facing*f.ox, margin, w.W-margin)
				f.td = clamp(lead.D+f.od, s.Zone[0], s.Zone[1])
				if f.r.IntN(TPS*25) == 0 { // now and then one wanders off for a while
					f.solo, f.wait = TPS*(4+f.r.IntN(10)), 0
				}
			}
			dx, dd := f.tx-f.X, (f.td-f.D)*depth
			dist := math.Hypot(dx, dd)
			want, acc := cruise*min(1, dist/20), cruise*1.5*dt
			switch {
			case meal >= 0: // food! several times its usual pace, and quick off the mark
				want = max(cruise*5, 12) * min(1, dist/8)
				acc = want * 1.5 * dt
			case follow:
				want *= 1.3 // followers catch up
			}
			var vx, vd float64
			if dist > 0.01 {
				vx, vd = dx/dist*want, dd/dist*want
			}
			for j := g.First; j < g.First+g.Size; j++ { // keep a little apart
				if j == i {
					continue
				}
				o := &w.Fish[j]
				ex, ed := f.X-o.X, (f.D-o.D)*depth
				if d := math.Hypot(ex, ed); d < max(5, g.Genome.L*0.9) && d > 0.001 {
					vx += ex / d * cruise * 0.5
					vd += ed / d * cruise * 0.5
				}
			}
			f.VX += clamp(vx-f.VX, -acc, acc)
			f.VD += clamp(vd-f.VD, -acc, acc)
			if f.Turning > 0 {
				f.VX *= 0.9
				if f.Turning--; f.Turning == 0 {
					f.Facing = -f.Facing
				}
			} else if f.VX*f.Facing < -1.5 {
				f.Turning = 9
			}
			f.X = clamp(f.X+f.VX*dt, margin, w.W-margin)
			f.D = clamp(f.D+f.VD/depth*dt, 0, 1)
			f.Phase += dt * (1.2 + 3*math.Hypot(f.VX, f.VD)/max(cruise, 1))
			if meal >= 0 && math.Hypot(f.tx-f.X, (f.td-f.D)*depth) < 2.5 {
				w.Food = slices.Delete(w.Food, meal, meal+1) // gulp
			}
		}
	}
	w.Tick++
}

// choose picks somewhere new for a leader or a loner when it gets there or gets bored.
func (f *Fish) choose(s *art.Species, w float64) {
	if f.wait--; f.wait > 0 && math.Hypot(f.tx-f.X, (f.td-f.D)*depth) > 3 {
		return
	}
	r := f.r
	secs := func(lo, hi float64) int { return int((lo + r.Float64()*(hi-lo)) * TPS) }
	in := func(lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }
	switch {
	case s.Home > 0: // potter about near home
		f.tx = clamp(f.hx+in(-s.Home, s.Home), margin, w-margin)
		f.td, f.wait = in(s.Zone[0], s.Zone[1]), secs(1, 4)
	case s.Bottom:
		f.tx, f.td, f.wait = clamp(f.X+in(-70, 70), margin, w-margin), 1, secs(1, 3)
		if r.IntN(25) == 0 {
			f.td = 0.03 // a dash to the surface for a gulp of air, as corydoras do
		}
		if r.IntN(4) == 0 {
			f.tx, f.wait = f.X, secs(1, 4) // rest
		}
	case s.Glass:
		f.tx = clamp(f.X+in(-25, 25), margin, w-margin)
		f.td, f.wait = clamp(f.D+in(-0.12, 0.12), s.Zone[0], s.Zone[1]), secs(2, 6)
	default:
		f.td, f.wait = in(s.Zone[0], s.Zone[1]), secs(3, 9)
		if r.IntN(10) < 3 {
			f.tx = clamp(f.X+in(-60, 60), margin, w-margin)
		} else {
			f.tx = in(margin, w-margin)
		}
		if r.IntN(5) == 0 {
			f.tx, f.td, f.wait = f.X, f.D, secs(1, 3) // hover
		}
	}
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
