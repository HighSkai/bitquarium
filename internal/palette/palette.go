// Package palette holds the hand-tuned color ramps every part is painted with.
package palette

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// Ramp slots. Templates and generators paint with these, never with raw colors.
const (
	Empty uint8 = iota
	Outline
	Deep
	Shade
	Base
	Light
	Highlight
)

// Ramp is indexed by slot: transparent, outline, deep, shade, base, light, highlight.
type Ramp [7]color.RGBA

type Material struct {
	Name string
	Ramp Ramp
}

// Material names double as the color names shown in the builder.
var mats = []Material{
	{Name: "none"},
	{"shadow", R("#1B1714", "#1B1714", "#1B1714", "#1B1714", "#1B1714", "#1B1714")},

	// leaves and needles
	{"pine foliage", R("#B6D35A", "#7BAA3C", "#4E8236", "#2F5A33", "#1C3A2E", "#13261F")},
	{"dark pine", Shifted("#3B6B3A")},
	{"blue-green", Shifted("#4F8A6E")},
	{"sage", Shifted("#7E9C74")},
	{"emerald", Shifted("#2E8B57")},
	{"glossy green", Shifted("#2F6E3A")},
	{"cream leaf", Shifted("#C9D69A")},
	{"fresh green", Shifted("#6FA83E")},
	{"olive green", Shifted("#7D8F4E")},
	{"silver-green", Shifted("#8FA38A")},
	{"spring green", Shifted("#8BC34A")},
	{"summer green", Shifted("#5E9B3C")},
	{"leaf green", Shifted("#3F7A3A")},
	{"dark leaf", Shifted("#2E5A33")},
	{"fern green", Shifted("#5C8F44")},
	{"willow green", Shifted("#9CBF4A")},
	{"golden willow", Shifted("#C8C24A")},

	// autumn
	{"crimson", Shifted("#B8323A")},
	{"sunset orange", Shifted("#D9692B")},
	{"burgundy", Shifted("#7A2338")},
	{"gold", Shifted("#E0B12E")},
	{"copper", Shifted("#B5652F")},
	{"rust", Shifted("#A65428")},

	// flowers and fruit
	{"cherry blossom", R("#FFE3EC", "#F9B8CC", "#EE8AAA", "#C8638A", "#8E4368", "#5E2A47")},
	{"deep pink", Shifted("#E0608C")},
	{"blossom white", R("#FFFFFF", "#F6F1F3", "#E9DEE4", "#CDBBC6", "#A28FA0", "#6E5A6C")},
	{"lilac", Shifted("#B79AD8")},
	{"violet", Shifted("#7E57C2")},
	{"violet-blue", Shifted("#7B6FD6")},
	{"magenta", Shifted("#D02F8E")},
	{"hot pink", Shifted("#E8368F")},
	{"coral", Shifted("#F2765F")},
	{"blob pink", Shifted("#D9A0A2")},
	{"red", Shifted("#D12F2F")},
	{"purple", Shifted("#9C3FB5")},
	{"orange", Shifted("#EF8A24")},
	{"yellow", Shifted("#E8C53A")},
	{"persimmon", Shifted("#E86A1C")},
	{"red buds", Shifted("#A33B3B")},
	{"green buds", Shifted("#7FA33B")},
	{"snow", R("#FFFFFF", "#EEF4FB", "#D5E3F2", "#AFC4DD", "#8099BA", "#56688A")},

	// bark
	{"pine bark", R("#C08A5B", "#9A6440", "#74472F", "#523222", "#35211A", "#24150F")},
	{"juniper bark", Shifted("#8A4B33")},
	{"maple grey", Shifted("#8A8378")},
	{"elm bark", Shifted("#7A6A57")},
	{"cherry bark", Shifted("#5A2E2A")},
	{"birch", R("#FFFFFF", "#F0EEE8", "#DAD6CC", "#B5AFA2", "#6E675E", "#2E2A26")},
	{"ficus grey", Shifted("#A8A39A")},
	{"deadwood", R("#FBF8F0", "#E6E0D2", "#C9C0AD", "#A0977F", "#736B5C", "#47413A")},
	{"stone", R("#CFC9BE", "#A8A196", "#857E73", "#655F57", "#47423D", "#2B2825")},

	// glazes and clays
	{"celadon", R("#D7EBD0", "#A8CDB0", "#7FAE94", "#5A8774", "#3E6158", "#2A4440")},
	{"unglazed brown", Shifted("#8A5A3C")},
	{"red clay", Shifted("#A0482E")},
	{"purple clay", Shifted("#6B4448")},
	{"cobalt", Shifted("#2F5DA8")},
	{"namako", Shifted("#4F6F8F")},
	{"oxblood", Shifted("#7A1F22")},
	{"matte black", Shifted("#2B2A2C")},
	{"crackle white", R("#FAF7EF", "#EDE8DA", "#D9D2BF", "#B8AF98", "#8C836E", "#5E5747")},
	{"porcelain", R("#FFFFFF", "#F2F5F8", "#DCE3EA", "#B7C3CF", "#8794A3", "#56606E")},
	{"ochre", Shifted("#C08A2E")},
	{"moss glaze", Shifted("#5E7A3A")},
	{"slate", Shifted("#5A6470")},

	// soils
	{"akadama", R("#E0A066", "#C27A43", "#9C5A30", "#6E3E25", "#47281B", "#2E1A12")},
	{"moss", Shifted("#5F8F3A")},
	{"deep moss", Shifted("#3F6B30")},
	{"lava", R("#6B6566", "#4A4446", "#353032", "#262224", "#1B1819", "#121011")},
	{"pumice", Shifted("#D8D0BC")},

	// aquarium substrate and hardscape
	{"sand", Shifted("#CDB68A")},
	{"aquasoil", Shifted("#6B5442")},
	{"seiryu", Shifted("#6E7781")},
	{"driftwood", Shifted("#7A5638")},

	// reef
	{"aragonite", Shifted("#E2D9C2")},
	{"live rock", Shifted("#8C7468")},
	{"coralline", Shifted("#A05AA8")},

	// fish
	{"silver", R("#FFFFFF", "#E4ECF2", "#B9C6D2", "#8796A6", "#5A6878", "#323C48")},
	{"neon blue", Shifted("#2FB5F0")},
	{"crab", Shifted("#D97757")},

	// sky above the waterline, deepest at the top
	{"sky", Shifted("#5FAEE3")},
	{"cloud", R("#FFFFFF", "#F4F8FC", "#E2EBF5", "#C9D6E6", "#A9BBD3", "#8A9DB8")},

	// the deep: silt, basalt, and light made by living things
	{"silt", Shifted("#6B6470")},
	{"abyss silt", Shifted("#3E3A48")},
	{"basalt", Shifted("#4A4A56")},
	{"glow cyan", R("#FFFFFF", "#C8FFFF", "#7AF2FF", "#36CDE6", "#1A8FB0", "#0E5070")},
	{"glow green", R("#FFFFFF", "#D8FFC8", "#9CF27A", "#5ED03A", "#2E9A1E", "#175A10")},
	{"glow pink", R("#FFFFFF", "#FFD8EE", "#FFA0D2", "#F066B2", "#B83486", "#6E1A50")},
	{"glow violet", R("#FFFFFF", "#E8DAFF", "#C4A2FF", "#9C70F2", "#6A40C2", "#3A2078")},

	// kelp forests, flooded forests, wrecks and the ice
	{"kelp", Shifted("#8C7A2C")},
	{"dark kelp", Shifted("#5E5A24")},
	{"dead leaf", Shifted("#8A5A2E")},
	{"ship wood", Shifted("#6B4A32")},
	{"ice", R("#FFFFFF", "#EAF7FC", "#CBE9F4", "#9DCFE4", "#6FAAC8", "#3F7A9C")},

	// water, lightest slot at the surface
	{"fresh water", Shifted("#2F7F7A")},
	{"kelp water", Shifted("#3E8A66")},
	{"blackwater", R("#C9964F", "#A57638", "#80572A", "#5E3E20", "#402A17", "#24170D")},
	{"ice water", R("#E6F6FB", "#A8D8EA", "#78B9D6", "#4F94BA", "#336F97", "#1E4A6C")},
	{"wreck water", Shifted("#2A6A86")},
	{"reef water", Shifted("#1E64B4")},
	{"twilight water", R("#4A78B4", "#3A64A0", "#2D518A", "#223F72", "#192F5A", "#0F1E3E")},
	{"abyss water", R("#1F3458", "#172846", "#111E37", "#0C162A", "#08101F", "#040810")},
}

// Names lists every material, for tests that check them all.
func Names() []string {
	var out []string
	for _, m := range mats[2:] {
		out = append(out, m.Name)
	}
	return out
}

// ID returns the material registered under name. Names are compiled in, so a miss is a bug.
func ID(name string) uint8 {
	for i, m := range mats {
		if m.Name == name {
			return uint8(i)
		}
	}
	panic("palette: unknown material " + name)
}

func Mat(id uint8) *Ramp { return &mats[id].Ramp }

// Glow reports whether a material makes its own light, so distance and dark
// water don't dim it.
func Glow(id uint8) bool { return strings.HasPrefix(mats[id].Name, "glow ") }

// R builds a ramp in the order the plan's tables list it: highlight down to outline.
func R(highlight, light, base, shade, deep, outline string) Ramp {
	return Ramp{{}, Hex(outline), Hex(deep), Hex(shade), Hex(base), Hex(light), Hex(highlight)}
}

func Hex(s string) color.RGBA {
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b); err != nil {
		panic("palette: bad color " + s)
	}
	return color.RGBA{r, g, b, 255}
}

// Shifted builds a ramp from one base color the way pixel artists do by hand:
// lighter steps drift toward yellow, darker steps toward blue-purple.
func Shifted(base string) Ramp {
	b := Hex(base)
	h, s, l := toHSL(b)
	at := func(lum, dh, ds float64) color.RGBA {
		target := 60.0
		if dh < 0 {
			target = 250
		}
		return fromHSL(toward(h, target, math.Abs(dh)), clamp01(s+ds), clamp01(lum))
	}
	return Ramp{{},
		at(l*0.32, -22, 0.08),
		at(l*0.5, -16, 0.05),
		at(l*0.75, -8, 0.03),
		b,
		at(l+(1-l)*0.15, 12, -0.02),
		at(l+(1-l)*0.36, 24, -0.08),
	}
}

// toward moves hue h by up to deg degrees along the short way to target.
func toward(h, target, deg float64) float64 {
	d := math.Mod(target-h+540, 360) - 180
	if math.Abs(d) <= deg {
		return target
	}
	if d < 0 {
		deg = -deg
	}
	return math.Mod(h+deg+360, 360)
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func toHSL(c color.RGBA) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := max(r, g, b), min(r, g, b)
	l = (mx + mn) / 2
	d := mx - mn
	if d == 0 {
		return 0, 0, l
	}
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = math.Mod((g-b)/d+6, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func fromHSL(h, s, l float64) color.RGBA {
	c := (1 - math.Abs(2*l-1)) * s
	hp := math.Mod(h/60+6, 6)
	x := c * (1 - math.Abs(math.Mod(hp, 2)-1))
	var r, g, b float64
	switch int(hp) {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	m := l - c/2
	u := func(v float64) uint8 { return uint8(math.Round(clamp01(v+m) * 255)) }
	return color.RGBA{u(r), u(g), u(b), 255}
}
