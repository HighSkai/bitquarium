package scene

import (
	"math"
	"testing"
)

// A jelly drifts a fraction of a pixel a second, and wrapping round the
// screen edge must not move it at all.
func TestJellyDriftsSlowly(t *testing.T) {
	j := &jelly{x: 100, vx: 0.3, w: 480, period: 5, top: 10, low: 200, y: 50}
	for range 600 { // ten seconds
		j.update(1.0 / 60)
	}
	if math.Abs(j.x-103) > 0.01 {
		t.Fatalf("after 10 s at 0.3 px/s the jelly is at x=%.2f, want 103", j.x)
	}
	j.x, j.vx = 489.9, 0.6
	j.update(1)
	if math.Abs(j.x-(-9.5)) > 0.01 {
		t.Fatalf("drifting off the right edge put the jelly at x=%.2f, want -9.5", j.x)
	}
}
