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

// Group is fish of one species that share a look and a layer, and school if they can.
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
// fishkeeper would: a centerpiece, a main school, and bottom, top and rock
// dwellers when there is room. On a reef, the clownfish live at anemone (world x).
func New(seed uint64, reef bool, w float64, screens, perScreen int, speed, anemone float64) *World {
	r := rand.New(rand.NewPCG(seed, 0xF15F))
	world := &World{W: w, Speed: speed}
	budget := perScreen * screens
	byName := map[string]*art.Species{}
	for _, s := range append(art.Freshwater, art.Reef...) {
		byName[s.Name] = s
	}
	pickOf := func(names ...string) *art.Species { return byName[names[r.IntN(len(names))]] }

	// add puts n fish of s in layer, starting at x (or anywhere, if x < 0)
	add := func(s *art.Species, n, layer int, x float64) {
		if n <= 0 {
			return
		}
		g := Group{Genome: art.NewGenome(r, s), Layer: layer, First: len(world.Fish), Size: n}
		if x < 0 {
			x = margin + r.Float64()*(w-2*margin)
		}
		d := s.Zone[0] + r.Float64()*(s.Zone[1]-s.Zone[0])
		for i := range n {
			f := Fish{X: x, D: d, Facing: 1, hx: x, r: rand.New(rand.NewPCG(seed, uint64(len(world.Fish))))}
			if r.IntN(2) == 0 {
				f.Facing = -1
			}
			if i > 0 {
				f.ox, f.od = 4+r.Float64()*float64(6+2*n), (r.Float64()-0.5)*0.14
				f.X = clamp(x-f.Facing*f.ox, margin, w-margin)
				f.D = clamp(d+f.od, 0, 1)
			}
			world.Fish = append(world.Fish, f)
		}
		world.Groups = append(world.Groups, g)
		budget -= n
	}
	size := func(s *art.Species) int {
		return min(s.Group[0]+r.IntN(s.Group[1]-s.Group[0]+1)*screens, s.Group[1]*screens)
	}

	if reef {
		add(byName["clownfish"], 2, 1, anemone) // a pair, always, at home in the anemone
		star := pickOf("blue tang", "yellow tang")
		add(star, 1, 1+r.IntN(2), -1)
		if budget >= 5 {
			s := byName["royal gramma"]
			add(s, min(size(s), 2), 1, -1)
		}
		if budget >= 6 {
			s := byName["firefish"]
			add(s, min(size(s), 2), 2, -1)
		}
		if budget >= 8 && r.IntN(2) == 0 {
			add(byName["mandarin"], 1, 2, -1)
		}
		for budget > 0 {
			s := byName["green chromis"]
			add(s, max(min(budget, s.Group[1]*screens), min(budget, 3)), []int{0, 1, 1}[r.IntN(3)], -1)
		}
		return world
	}

	// the centerpiece first, so even "few" has a star
	star := pickOf("angelfish", "dwarf gourami", "betta")
	add(star, min(size(star), max(1, budget/3)), 1+r.IntN(2), -1)
	if budget >= 6 && r.IntN(10) < 7 {
		s := byName["corydoras"]
		add(s, min(size(s), budget/3), 2, -1)
	}
	if budget >= 8 && r.IntN(10) < 4 {
		s := byName["hatchetfish"]
		add(s, min(size(s), budget/3), r.IntN(3), -1)
	}
	if budget >= 5 && r.IntN(10) < 4 {
		s := byName["otocinclus"]
		add(s, min(size(s), 2), 2, -1)
	}
	// the main school takes what's left
	for budget > 0 {
		s := pickOf("neon tetra", "cardinal tetra", "harlequin rasbora", "guppy")
		n := max(min(budget, s.Group[1]*screens), min(budget, 3))
		add(s, n, []int{0, 1, 1, 1, 2}[r.IntN(5)], -1)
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
			if i == g.First {
				f.choose(s, w.W)
			} else { // followers hold their spot behind the leader
				f.tx = clamp(lead.X-lead.Facing*f.ox, margin, w.W-margin)
				f.td = clamp(lead.D+f.od, s.Zone[0], s.Zone[1])
			}
			dx, dd := f.tx-f.X, (f.td-f.D)*depth
			dist := math.Hypot(dx, dd)
			want := cruise * min(1, dist/20)
			if i != g.First {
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
