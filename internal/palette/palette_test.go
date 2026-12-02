package palette

import "testing"

func TestShiftedRampGetsLighterSlotBySlot(t *testing.T) {
	for _, base := range []string{"#8A5A3C", "#2F5DA8", "#7FAE94", "#202020"} {
		r := Shifted(base)
		for s := Outline; s < Highlight; s++ {
			_, _, a := toHSL(r[s])
			_, _, b := toHSL(r[s+1])
			if a >= b {
				t.Errorf("%s: slot %d (%v) is not darker than slot %d (%v)", base, s, r[s], s+1, r[s+1])
			}
		}
	}
}

// Every ramp must step from dark to light, or shading flips somewhere.
func TestEveryRampGetsLighter(t *testing.T) {
	luma := func(s uint8, r *Ramp) float64 {
		c := r[s]
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	for _, name := range Names() {
		r := Mat(ID(name))
		for s := Outline; s < Highlight; s++ {
			if luma(s, r) >= luma(s+1, r) {
				t.Errorf("%s: slot %d (%v) is not darker than slot %d (%v)", name, s, r[s], s+1, r[s+1])
			}
		}
	}
}
