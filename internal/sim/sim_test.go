package sim

import "testing"

// Every pane steps its own copy of the world; they only agree if stepping is exact.
func TestSameSeedSameFish(t *testing.T) {
	a, b := New(42, "fresh", 1400, 3, 10, 1, 0), New(42, "fresh", 1400, 3, 10, 1, 0)
	for range 10_000 {
		a.Step()
		b.Step()
	}
	for i := range a.Fish {
		fa, fb := a.Fish[i], b.Fish[i]
		if fa.X != fb.X || fa.D != fb.D || fa.Facing != fb.Facing || fa.Phase != fb.Phase {
			t.Fatalf("fish %d differs after 10,000 ticks: %+v vs %+v", i, fa, fb)
		}
	}
}

func TestFishStayInTheTank(t *testing.T) {
	for seed := range uint64(32) {
		w := New(seed, []string{"fresh", "blackwater", "reef", "kelp", "wreck", "ice", "twilight", "deep"}[seed%8], 480, 1, []int{5, 10, 20}[seed%3], 1.5, 200)
		if len(w.Fish) == 0 {
			t.Fatalf("seed %d: no fish", seed)
		}
		moved := 0.0
		start := w.Fish[0].X
		for range 3000 {
			w.Step()
			for i, f := range w.Fish {
				if f.X < 0 || f.X > w.W || f.D < 0 || f.D > 1 {
					t.Fatalf("seed %d fish %d left the tank: x=%.1f d=%.2f", seed, i, f.X, f.D)
				}
			}
			moved = max(moved, abs(w.Fish[0].X-start))
		}
		if moved < 5 {
			t.Errorf("seed %d: the first fish never swam anywhere", seed)
		}
	}
}

func TestFishCountFollowsTheSetting(t *testing.T) {
	for _, c := range []struct {
		setting  string
		screens  int
		min, max int
	}{{"few", 1, 4, 9}, {"some", 1, 9, 15}, {"lots", 2, 39, 47}} {
		n := len(New(7, "fresh", 480*float64(c.screens), c.screens, PerScreen(c.setting), 1, 0).Fish)
		if n < c.min || n > c.max {
			t.Errorf("%s on %d screens: %d fish, want %d–%d", c.setting, c.screens, n, c.min, c.max)
		}
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func TestClownfishStayHome(t *testing.T) {
	w := New(3, "reef", 1400, 3, 10, 1, 900)
	g := w.Groups[0]
	if g.Genome.Name != "clownfish" {
		t.Fatalf("first reef group is %s, want the clownfish", g.Genome.Name)
	}
	for range 20_000 {
		w.Step()
		for _, f := range w.Fish[g.First : g.First+g.Size] {
			if abs(f.X-900) > 60 {
				t.Fatalf("a clownfish wandered to x=%.0f, far from its anemone at 900", f.X)
			}
		}
	}
}

// A pinch of food draws the fish in fast, all of it gets eaten long before it
// would sink into the sand, the fish then go back about their business, and
// panes that feed at the same tick stay in step.
func TestFeedingIsEatenAndFishSettle(t *testing.T) {
	for _, theme := range []string{"fresh", "reef", "deep"} {
		a, b := New(7, theme, 412, 1, 10, 0.6, 200), New(7, theme, 412, 1, 10, 0.6, 200)
		for range 5 * TPS {
			a.Step()
			b.Step()
		}
		a.Feed(150, 0.2)
		b.Feed(150, 0.2)
		if len(a.Food) < 2 || len(a.Food) > 4 {
			t.Fatalf("%s: a pinch is %d flakes", theme, len(a.Food))
		}
		ticks := 0
		for len(a.Food) > 0 {
			if ticks++; ticks > 30*TPS {
				t.Fatalf("%s: %d flakes still uneaten after 30 s", theme, len(a.Food))
			}
			a.Step()
			b.Step()
		}
		a.Step()
		b.Step()
		for i, f := range a.Fish {
			if f.hungry {
				t.Fatalf("%s: fish %d still after food that's gone", theme, i)
			}
			if g := b.Fish[i]; f.X != g.X || f.D != g.D {
				t.Fatalf("%s: fish %d differs between panes after feeding", theme, i)
			}
		}
		t.Logf("%s: eaten in %.1f s", theme, float64(ticks)/TPS)
	}
}
