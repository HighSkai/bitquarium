package scene

import (
	"math/rand/v2"
	"testing"

	"github.com/HighSkai/bitquarium/internal/sim"
	"github.com/HighSkai/bitquarium/internal/tank"
)

func TestChestGushesAndItsCoinsSettleThenFade(t *testing.T) {
	f := &fx{r: rand.New(rand.NewPCG(1, 2)), speed: 1, skyH: 20, w: 480, h: 270}
	f.spill(&tank.Chest{X: 100, Y: 200, Floor: 215}, true)
	if len(f.coins) < 3 {
		t.Fatalf("only %d coins tossed out", len(f.coins))
	}
	for range 3 * sim.TPS {
		f.update()
	}
	if len(f.gushes) < 10 {
		t.Errorf("only %d bubbles gushed out", len(f.gushes))
	}
	for i, c := range f.coins {
		if c.y != c.floor || c.floor < 216 || c.floor > 219 {
			t.Errorf("coin %d at y %.1f, not lying on the sand in front of the chest", i, c.y)
		}
	}
	for range 10 * sim.TPS {
		f.update()
	}
	if len(f.coins) != 0 {
		t.Errorf("%d coins never faded", len(f.coins))
	}
}
