// Package sim moves the fish. It works in world coordinates (x in canvas
// pixels across every screen, depth from 0 at the surface to 1 on the sand),
// knows nothing about screens, and is deterministic: every pane that steps
// the same world the same number of ticks gets the same fish.
package sim

import (
	"math"
	"math/rand/v2"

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
	r       *rand.Rand
}

type World struct {
	W      float64
	Speed  float64
	Groups []Group
	Fish   []Fish
	Tick   int64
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
func New(seed uint64, reef bool, w float64, screens, perScreen int, speed, anemone float64) *World {
	r := rand.New(rand.NewPCG(seed, 0xF15F))
	world := &World{W: w, Speed: speed}
	budget := perScreen * screens
	cast := art.Freshwater
	if reef {
		cast = art.Reef
	}
	byName := map[string]*art.Species{}
	for _, s := range cast {
		byName[s.Name] = s
	}
	pickOf := func(names ...string) *art.Species { return byName[names[r.IntN(len(names))]] }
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

	var star *art.Species
	if reef {
		add(byName["clownfish"], 2, 1, anemone) // a pair, always, at home in the anemone
		star = pickOf("blue tang", "yellow tang", "powder blue tang")
	} else {
		star = pickOf("angelfish", "dwarf gourami", "betta", "pearl gourami", "german blue ram")
	}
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
	for gi := range w.Groups {
		g := &w.Groups[gi]
		s := g.Genome.Species
		cruise := s.Speed * w.Speed
		lead := &w.Fish[g.First]
		for i := g.First; i < g.First+g.Size; i++ {
			f := &w.Fish[i]
			follow := s.School && i != g.First && f.solo == 0
			if follow { // hold a loose spot behind the leader
				f.tx = clamp(lead.X-lead.Facing*f.ox, margin, w.W-margin)
				f.td = clamp(lead.D+f.od, s.Zone[0], s.Zone[1])
				if f.r.IntN(TPS*25) == 0 { // now and then one wanders off for a while
					f.solo, f.wait = TPS*(4+f.r.IntN(10)), 0
				}
			} else {
				f.choose(s, w.W)
				if f.solo > 0 {
					f.solo--
				}
			}
			dx, dd := f.tx-f.X, (f.td-f.D)*depth
			dist := math.Hypot(dx, dd)
			want := cruise * min(1, dist/20)
			if follow {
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
			acc := cruise * 1.5 * dt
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
