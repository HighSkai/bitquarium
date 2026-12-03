package scene

import (
	"math"
	"math/rand/v2"
	"testing"
)

// A jelly swims at a calm pace, never flying across the screen, yet it does
// get around: up and down the water and some way across it.
func TestJellySwimsCalmly(t *testing.T) {
	for seed := range uint64(20) {
		j := &jelly{r: rand.New(rand.NewPCG(seed, 1)), x: 300, y: 100, period: 2, drift: 0.4, w: 640, top: 10, low: 230}
		j.goal = j.y
		minY, maxY, minX, maxX, fastest := j.y, j.y, j.x, j.x, 0.0
		for range 120 * 60 { // two minutes
			j.update(1.0 / 60)
			minY, maxY, minX, maxX = min(minY, j.y), max(maxY, j.y), min(minX, j.x), max(maxX, j.x)
			fastest = max(fastest, math.Hypot(j.vx, j.vy))
			if j.x < 0 || j.x > j.w || j.y < j.top || j.y > j.low {
				t.Fatalf("seed %d: jelly left the water at (%.1f, %.1f)", seed, j.x, j.y)
			}
		}
		if fastest > 16 {
			t.Errorf("seed %d: jelly reached %.1f px/s; it should never dart", seed, fastest)
		}
		if maxY-minY < 60 || maxX-minX < 15 {
			t.Errorf("seed %d: jelly only roamed %.0f px down and %.0f across in two minutes", seed, maxY-minY, maxX-minX)
		}
	}
}
