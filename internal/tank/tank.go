// Package tank lays out one pane's aquarium from the seed: sky, water, sand,
// hardscape and plants, placed the way an aquascaper would.
//
// Each pane composes only its own screen, seeded by the seed and its place in
// the world, so every run of the same seed on the same monitors looks the same.
package tank

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/HighSkai/bitquarium/internal/art"
	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Pane is a screen's canvas size, its left edge in the world, and the world's width.
type Pane struct{ W, H, X, World int }

type Item struct {
	Img          *image.RGBA   // as it stands still
	Poses        []*image.RGBA // leaning fully left to fully right; nil if it doesn't sway
	PoseX        int           // how much wider each side a pose is than Img
	X, Y         int           // Img's top-left, in pane pixels
	Z            float64       // 0 at the back glass, 1 at the front: the draw order
	Kind         string
	RootX, RootY int         // where it is planted, in pane pixels
	OnSand       bool        // planted in the sand rather than on rock
	Clipped      bool        // its generator drew past its canvas (an art bug)
	Open         *image.RGBA // the treasure chest with its lid up; nil for everything else
	Emerges      bool        // it rises up out of the water, so it shows over the waterline
}

type Tank struct {
	Pane
	Theme string      // one of Themes
	SkyH  int         // rows of sky (or ice) above the waterline
	Water *image.RGBA // sky and water
	Items []Item      // back to front; the first is the sand
	Stone *[2]int     // where an air stone bubbles from, if there is one
	Vents [][2]int    // where deep-sea vents smoke from
	Chest *Chest      // the treasure chest, if it's on this screen
	seed  uint64
}

// Chest is where the treasure chest's mouth is, the sand row it stands on,
// and its depth, for the bubbles and coins it lets out when its lid lifts.
type Chest struct {
	X, Y, Floor int
	Z           float64
}

// Themes are the kinds of tank, from the surface down.
var Themes = []string{"fresh", "blackwater", "reef", "kelp", "wreck", "ice", "twilight", "deep"}

// Theme picks the theme from the Tank setting; "random" lets the seed decide.
func Theme(setting string, seed uint64) string {
	if slices.Contains(Themes, setting) {
		return setting
	}
	return Themes[seed%uint64(len(Themes))]
}

// Deep reports whether a theme is far enough down that no sky shows and
// nothing bubbles.
func Deep(theme string) bool { return theme == "twilight" || theme == "deep" }

// WaterMat is the water's material for a theme.
func WaterMat(theme string) uint8 {
	return palette.ID(map[string]string{"fresh": "fresh water", "blackwater": "blackwater", "reef": "reef water", "kelp": "kelp water",
		"wreck": "wreck water", "ice": "ice water", "twilight": "twilight water", "deep": "abyss water"}[theme])
}

// SandTop is how far the sand reaches above the bottom edge in column x. It is
// a function of world x, so the sand line runs on unbroken across bezels.
func (t *Tank) SandTop(x int) int {
	wx := float64(t.X + x)
	return int(float64(t.H)*0.15 + 4*noise(t.seed, wx/45) + 2*noise(t.seed^0x5A4D, wx/13))
}

// Ground is the pane row where something at depth z is planted in column x:
// the back edge of the sand at z=0, nearly the bottom of the screen at z=1.
func (t *Tank) Ground(x int, z float64) int {
	top := t.H - t.SandTop(x)
	return top + int(z*float64(t.H-top)*0.8)
}

// CrabX is where the rare crab lives in a world worldW pixels wide, if this
// tank has one (about one in four). Like the anemone, it comes from the seed.
func CrabX(seed uint64, worldW int) (int, bool) {
	if hash(seed, 99) > -0.5 {
		return 0, false
	}
	return int(float64(worldW) * (0.1 + 0.4*(hash(seed, 98)+1))), true
}

// AnemoneX is where the clownfishes' anemone sits in a reef world worldW pixels
// wide. The tank and the fish both need it, so it comes from the seed alone.
func AnemoneX(seed uint64, worldW int) int {
	return int(float64(worldW) * (0.2 + 0.3*(hash(seed, 77)+1)))
}

// ChestX is where the rare treasure chest lies in a world worldW pixels wide,
// if this tank has one: about one shallow tank in five and one wreck in two,
// and never down in the dark.
func ChestX(seed uint64, worldW int, theme string) (int, bool) {
	odds := 0.2
	if theme == "wreck" {
		odds = 0.5
	}
	if Deep(theme) || (hash(seed, 55)+1)/2 > odds {
		return 0, false
	}
	return int(float64(worldW) * (0.12 + 0.38*(hash(seed, 56)+1))), true
}

func Build(seed uint64, theme string, p Pane, density float64) *Tank {
	r := rand.New(rand.NewPCG(seed, uint64(int64(p.X))))
	wr := palette.Mat(WaterMat(theme))
	skyH := max(8, int(float64(p.H)*0.075))
	switch {
	case Deep(theme):
		skyH = 0 // far below the surface
	case theme == "ice":
		skyH = max(10, int(float64(p.H)*0.09)) // the ice is thicker than the sky band
	}
	t := &Tank{Pane: p, Theme: theme, SkyH: skyH, Water: water(p.W, p.H, skyH, wr), seed: seed}
	if theme == "ice" {
		freeze(t.Water, skyH, seed, p.X, wr)
	}
	b := builder{Tank: t, r: r, fog: wr[palette.Base], waterH: float64(p.H-skyH) * 0.85, murk: Murk(theme)}
	b.focal = p.W / 3
	if r.IntN(2) == 0 {
		b.focal = p.W * 2 / 3
	}
	b.focal += int(between(r, -0.03, 0.03) * float64(p.W))
	b.lean = float64(sign(r)) * between(r, 0.15, 0.35)
	switch theme {
	case "reef":
		b.reef(density)
	case "blackwater":
		b.blackwater(density)
	case "kelp":
		b.kelp(density)
	case "wreck":
		b.wreck(density)
	case "ice":
		b.ice(density)
	case "twilight":
		b.twilight(density)
	case "deep":
		b.deep(density)
	default:
		b.freshwater(density)
	}
	if cx, ok := ChestX(seed, p.World, theme); ok && cx >= p.X && cx < p.X+p.W {
		b.chest(cx - p.X)
	}
	slices.SortStableFunc(t.Items, func(a, b Item) int { return cmpF(a.Z, b.Z) })
	return t
}

type builder struct {
	*Tank
	r       *rand.Rand
	fog     color.RGBA
	waterH  float64 // the height of open water, which sizes everything
	focal   int     // the focal point, at a third of the screen
	lean    float64 // the way every stone leans
	murk    float64 // how much even the nearest things fade into the water
	attach  []anchor
	sandMat uint8 // what the substrate is made of
	subH    int   // and how tall its sprite is
}

// anchor is a ledge on rock or a fork in wood where a plant or coral can grow.
type anchor struct {
	x, y int
	z    float64
	kind string // what it is on
}

// plant puts s with its root in column x at depth z, nudged sideways to stay on screen.
func (b *builder) plant(kind string, s art.Sprite, x int, z float64) Item {
	x = min(max(x, s.RootX), b.W-(s.C.W-s.RootX))
	n := len(b.Items)
	it := b.place(kind, s, x, b.Ground(x, z), z)
	if len(b.Items) > n {
		b.Items[n].OnSand = true
		it.OnSand = true
		b.settle(it, s)
	}
	return it
}

// settle heaps a little sand around the foot of what was just planted, as if
// it had lain there a while: an uneven drift along each stretch where it
// meets the bed, taller the wider the stretch, running out a little past
// either end. The drift is its own item just in front, in the bed's own
// shades and fog, so it melts into the sand. The chest and the wreck heap
// their own, and fallen leaves lie on top.
func (b *builder) settle(it Item, s art.Sprite) {
	if it.Kind == "chest" || it.Kind == "wreck" || it.Kind == "litter" {
		return
	}
	c := s.C
	var spans [][2]int // the stretches where it meets the sand, small gaps bridged
	for x := range c.W {
		touches := false
		for y := max(0, s.RootY-2); y < min(c.H, s.RootY+2); y++ {
			touches = touches || c.Filled(x, y)
		}
		switch n := len(spans); {
		case !touches:
		case n > 0 && x-spans[n-1][1] <= 4:
			spans[n-1][1] = x
		default:
			spans = append(spans, [2]int{x, x})
		}
	}
	const pad = 8 // as far as a drift runs out past its stretch
	heights := make([]float64, c.W+2*pad)
	tallest := 0.0
	for _, sp := range spans {
		hm := min(3.5, max(1, 0.08*float64(sp[1]-sp[0]+1)+0.6))
		run := max(2, hm*2)
		for x := sp[0] - int(run); x <= sp[1]+int(run); x++ {
			wx := float64(b.X + it.X + x)
			v := noise(b.seed^0xD21F7, wx/6+float64(it.RootY)*0.37) + 0.5*noise(b.seed^0xD21F8, wx/2.3) // like the swell on the water
			taper := max(0, min(1, (float64(x-sp[0])+run)/run, (float64(sp[1]-x)+run)/run))
			heights[x+pad] = max(heights[x+pad], hm*(1+0.6*v)*taper)
			tallest = max(tallest, heights[x+pad])
		}
	}
	if tallest < 0.5 {
		return
	}
	d := canvas.New(len(heights), int(tallest)+2)
	ox, oy := it.X-pad, it.RootY-d.H+1 // its bottom row is the row it's planted on
	for i, h := range heights {
		x := ox + i
		if h < 0.5 || x < 0 || x >= b.W {
			continue
		}
		crest := it.RootY - int(h+0.5)
		for y := crest; y <= it.RootY; y++ {
			slot := b.bedSlot(x, y)
			switch g := hash(b.seed^0x6EA1, int64(x)*7919+int64(y)); {
			case y == crest && g < 0.4 && slot < palette.Highlight:
				slot++ // the crest catches the light
			case g > 0.86 && slot > palette.Deep: // loose grains, like the bed's
				slot--
			case g < -0.86 && slot < palette.Light:
				slot++
			}
			d.Set(i, y-oy, b.sandMat, slot, 0)
		}
	}
	d, cx, cy := d.Crop() // just what's on screen
	if d.W == 0 {
		return
	}
	img := art.Sprite{C: d}.Image(b.fog, b.murk*0.6)
	b.Items = append(b.Items, Item{Img: img, X: ox + cx, Y: oy + cy, Z: it.Z, Kind: "drift", RootX: it.RootX, RootY: it.RootY})
}

// bedSlot is the shade the sand bed has at pane pixel x, y, as Substrate
// draws it but for its loose grains.
func (b *builder) bedSlot(x, y int) uint8 {
	t := b.SandTop(x)
	y0 := b.H - t
	switch {
	case y < y0:
		return palette.Light // heaped up above the bed's back edge
	case y == y0:
		return palette.Highlight
	}
	stops := [...]uint8{palette.Light, palette.Base, palette.Shade, palette.Deep}
	pos := float64(y-y0) / float64(max(1, t)) * 3
	i := min(int(pos), 2)
	if art.Dither(x, y-(b.H-b.subH), min(1, max(0, (pos-float64(i)-0.3)*1.6))) {
		return stops[i+1]
	}
	return stops[i]
}

// fogAt is how far something at depth z fades into the water.
func (b *builder) fogAt(z float64) float64 {
	fog := b.murk * (1 - 0.5*z)
	if z < 0.3 { // further back fades more toward the water; a little jitter keeps neighbors apart
		fog += max(0, (0.3-z)/0.3*0.5+between(b.r, -0.05, 0.05))
	}
	return min(fog, 0.9)
}

func (b *builder) place(kind string, s art.Sprite, x, y int, z float64) Item {
	it := Item{Img: s.Image(b.fog, b.fogAt(z)), X: x - s.RootX, Y: y - s.RootY, Z: z, Kind: kind, RootX: x, RootY: y, Clipped: s.C.Clipped}
	if it.X < 0 || it.X+s.C.W > b.W {
		return it // wider than the screen: leave it out
	}
	if amp := swayPerPixel[kind] * float64(s.C.H); amp >= 0.5 {
		it.PoseX = int(math.Ceil(amp))
		for i := range Poses {
			it.Poses = append(it.Poses, lean(it.Img, it.RootY-it.Y, amp, float64(i)/float64(Poses-1)*2-1))
		}
	}
	b.Items = append(b.Items, it)
	for _, a := range s.Attach {
		b.attach = append(b.attach, anchor{it.X + a[0], it.Y + a[1], z + 0.01, kind})
	}
	return it
}

// grow draws one plant or coral of kind at size h in the clump's colors.
func (b *builder) grow(kind string, h float64, mat, mat2 uint8) art.Sprite {
	r := b.r
	switch kind {
	case "vallisneria":
		return art.Vallisneria(r, h, mat)
	case "stem":
		return art.StemPlant(r, h, mat, mat2)
	case "sword":
		return art.Sword(r, h, mat)
	case "crypt":
		return art.Crypt(r, h, mat)
	case "fern":
		return art.JavaFern(r, h, mat)
	case "anubias":
		return art.Anubias(r, h, mat)
	case "moss":
		return art.Moss(r, h, mat)
	case "hairgrass":
		return art.Hairgrass(r, h, mat)
	case "bacopa":
		return art.Bacopa(r, h, mat, mat2)
	case "staghorn":
		return art.Staghorn(r, h, mat, mat2)
	case "seapen":
		return art.SeaPen(r, h, mat, mat2)
	case "sponge":
		return art.Sponge(r, h, mat)
	case "blackcoral":
		return art.SeaFan(r, h, mat)
	case "tubeworms":
		return art.TubeWorms(r, h)
	case "brain":
		return art.Brain(r, h, mat)
	case "mushrooms":
		return art.Mushrooms(r, h, mat)
	case "zoanthids":
		return art.Zoanthids(r, h, mat, mat2)
	case "toadstool":
		return art.Toadstool(r, h, mat)
	case "seafan":
		return art.SeaFan(r, h, mat)
	case "caulerpa", "red algae":
		return art.Caulerpa(r, h, mat)
	case "kelp":
		return art.Kelp(r, h, mat)
	}
	panic("tank: no plant called " + kind)
}

// colors picks a clump's colors: its main color and, for two-tone kinds, the second.
func (b *builder) colors(kind string) (uint8, uint8) {
	switch kind {
	case "zoanthids":
		return art.Pick(b.r, "zoa rim"), art.Pick(b.r, "zoa middle")
	case "tubeworms":
		return 0, 0 // always white tubes and red plumes
	case "seapen":
		if b.Theme == "deep" {
			return art.Pick(b.r, kind), palette.ID("glow cyan")
		}
		return art.Pick(b.r, kind), 0
	}
	mat := art.Pick(b.r, kind)
	switch kind {
	case "stem":
		if b.r.IntN(3) == 0 {
			return mat, art.Pick(b.r, "stem tip") // red-topped rotala
		}
		return mat, mat
	case "staghorn":
		return mat, art.Pick(b.r, "staghorn tip")
	case "bacopa":
		return mat, art.Pick(b.r, "bacopa tip")
	}
	return mat, mat
}

// specimens plants n of one kind in one color, spaced apart around x and
// staggered a little forward and back, the tallest in the middle, so each
// plant stands clear of the next instead of melting into a clump.
func (b *builder) specimens(kind string, n, x int, spacing, z, h float64) {
	mat, mat2 := b.colors(kind)
	mid := float64(n-1) / 2
	for i := range n {
		off := float64(i) - mid
		px := x + int(off*spacing+between(b.r, -1.5, 1.5))
		ph := h * (1 - 0.25*math.Abs(off)/max(mid, 1)) * between(b.r, 0.92, 1.05)
		b.plant(kind, b.grow(kind, ph, mat, mat2), px, z+0.07*float64(i%2))
	}
}

// rows plants the back of the tank as two staggered rows. The far row holds
// the tallest plants and fades with distance; the near row is shorter and
// clearer and stands in the far row's gaps. Every few plants the kind (and
// color) changes, and a few open gaps let the water show through, so each
// plant reads on its own rather than as part of a hedge.
func (b *builder) rows(far, near []string, spacing, low, high, density float64, shape func(u float64) float64) {
	r, W := b.r, float64(b.W)
	step := spacing / density
	gaps := make([]float64, 2+r.IntN(2))
	for i := range gaps {
		gaps[i] = between(r, 0.08, 0.92) * W
	}
	row := func(kinds []string, x0, z0, z1, scale, fill float64) {
		kind, left := "", 0
		var mat, mat2 uint8
		for x := x0; x < W*0.98; x += step * between(r, 0.85, 1.15) {
			if left == 0 { // a new run: a different kind if there is one
				prev := kind
				for kind == prev {
					kind = kinds[r.IntN(len(kinds))]
					if len(kinds) == 1 {
						break
					}
				}
				mat, mat2 = b.colors(kind)
				left = 2 + r.IntN(2)
			}
			left--
			open := false
			for _, g := range gaps {
				open = open || math.Abs(x-g) < step*0.9
			}
			if open || r.Float64() > fill {
				continue
			}
			h := b.waterH * (low + (high-low)*shape(x/W)) * scale * between(r, 0.9, 1.05)
			b.plant(kind, b.grow(kind, h, mat, mat2), int(x), between(r, z0, z1))
		}
	}
	row(far, W*0.02, 0, 0.05, 1, 1)
	row(near, W*0.02+step/2, 0.16, 0.22, 0.62, 0.5) // a partial row, so the far plants show between
}

// shape picks the back's outline: a U, a slope down from behind the focal
// point, or a mound behind it.
func (b *builder) shape() func(u float64) float64 {
	uf := float64(b.focal) / float64(b.W)
	switch b.r.IntN(3) {
	case 0:
		return func(u float64) float64 { return math.Pow(math.Abs(2*u-1), 1.2) }
	case 1:
		return func(u float64) float64 { return 1 - math.Abs(u-uf)/max(uf, 1-uf) }
	}
	return func(u float64) float64 { return 0.25 + 0.75*math.Exp(-math.Pow((u-uf)*3, 2)) }
}

// mossy grows moss on up to n of the rocks' ledges. Moss is the only thing
// that grows on rock; every other plant and coral stands on the sand.
func (b *builder) mossy(n int) {
	var ledges []anchor
	for _, a := range b.attach {
		if a.kind == "rock" {
			ledges = append(ledges, a)
		}
	}
	b.r.Shuffle(len(ledges), func(i, j int) { ledges[i], ledges[j] = ledges[j], ledges[i] })
	for _, a := range ledges[:min(n, len(ledges))] {
		b.place("moss", art.Moss(b.r, b.waterH*between(b.r, 0.07, 0.11), art.Pick(b.r, "moss")), a.x, a.y, a.z)
	}
}

// pebbles scatters n small stones on the open sand: between the midground
// and the carpet, and along the very front, half of them drifted up against
// the focal hardscape.
func (b *builder) pebbles(n int, mats []uint8) {
	r, W := b.r, float64(b.W)
	for i := range n {
		x := r.Float64() * W
		if r.IntN(2) == 0 {
			x = float64(b.focal) + between(r, -0.18, 0.18)*W
		}
		z := between(r, 0.52, 0.74)
		if i%3 == 0 {
			z = between(r, 0.96, 1)
		}
		k := between(r, 4, 9)
		b.plant("pebble", art.Rock(r, k, k*between(r, 0.5, 0.8), between(r, -0.3, 0.3), mats[r.IntN(len(mats))]), int(x), z)
	}
}

func (b *builder) freshwater(density float64) {
	r, W := b.r, b.W
	sand := []string{"sand", "aquasoil"}[r.IntN(2)]
	stones := []uint8{palette.ID("stone"), palette.ID("slate"), palette.ID("ochre"), palette.ID("pumice")}
	b.sand(palette.ID(sand), stones)
	other := W - b.focal
	seiryu := palette.ID("seiryu")
	h := b.waterH

	switch r.IntN(3) {
	case 0: // Iwagumi: a main stone and its companions, all leaning one way, crypts in front of them
		b.rows([]string{"vallisneria", "bacopa", "stem"}, []string{"bacopa", "vallisneria"}, 26, 0.35, 0.85, density, b.shape())
		mw := h * between(r, 0.3, 0.4)
		b.plant("rock", art.Rock(r, mw, mw*between(r, 0.95, 1.2), b.lean, seiryu), b.focal, 0.45)
		side := float64(sign(r))
		for i, d := range []float64{0.75, -0.6, 1.35, -1.1}[:2+2*r.IntN(2)] {
			k := []float64{0.6, 0.5, 0.4, 0.35}[i]
			b.plant("rock", art.Rock(r, mw*k, mw*k*between(r, 0.8, 1.1), b.lean, seiryu), b.focal+int(d*side*mw), 0.38+0.2*float64(i%2))
		}
		b.specimens("crypt", 3, b.focal-int(side*mw*0.9), h*0.2, 0.62, h*0.16)
		if density >= 1 {
			b.specimens("crypt", 2, b.focal+int(side*mw*1.3), h*0.18, 0.62, h*0.13)
		}
	case 1: // Nature: driftwood with ferns, anubias and moss at its feet, swords at the other third
		b.rows([]string{"stem", "vallisneria", "bacopa"}, []string{"bacopa", "vallisneria"}, 26, 0.35, 0.85, density, b.shape())
		wood := palette.ID([]string{"driftwood", "deadwood"}[r.IntN(2)])
		it := b.plant("wood", art.Wood(r, h*between(r, 0.45, 0.6), wood), b.focal, 0.4)
		reach := float64(it.Img.Rect.Dx()) / 3
		b.plant("rock", art.Rock(r, h*0.12, h*0.1, b.lean, seiryu), b.focal+int(reach/2), 0.48)
		b.specimens("fern", 2, b.focal-int(reach), reach*0.6, 0.5, h*0.2)
		b.specimens("anubias", 2, b.focal+int(reach), reach*0.6, 0.55, h*0.11)
		b.specimens("moss", 1, b.focal, 0, 0.62, h*0.1)
		b.specimens("sword", 3, other, h*0.36, 0.42, h*0.4)
	default: // Dutch: no hardscape, a sword centerpiece and terraces of crypts
		b.rows([]string{"stem", "bacopa"}, []string{"bacopa", "vallisneria"}, 22, 0.35, 0.85, density, b.shape())
		b.specimens("sword", 3, b.focal, h*0.4, 0.4, h*0.46)
		b.specimens("crypt", 3, other, h*0.22, 0.5, h*0.2)
		if density >= 1 {
			b.specimens("crypt", 2, (b.focal+other)/2, h*0.2, 0.58, h*0.15)
		}
	}
	b.mossy(r.IntN(2) + int(density))
	b.specimens("moss", 2, b.focal+int(sign(r))*int(h*0.5), h*0.12, 0.66, h*0.09)

	// Front: a hairgrass carpet with an open sand path running back between the groups.
	path := (b.focal + other) / 2
	if r.IntN(2) == 0 {
		path = other
	}
	pathW := int(float64(W) * between(r, 0.08, 0.14))
	grass := art.Pick(r, "hairgrass")
	step := 6 / density
	for x := float64(W) * 0.02; x < float64(W)*0.98; x += step * between(r, 0.7, 1.3) {
		if d := math.Abs(x - float64(path)); d < float64(pathW)/2 || d < float64(pathW) && r.IntN(2) == 0 {
			continue // keep the path open, with a ragged edge
		}
		b.plant("hairgrass", art.Hairgrass(r, h*between(r, 0.04, 0.08), grass), int(x), between(r, 0.78, 0.95))
	}
	for i := range 3 + r.IntN(3) { // pebbles lining the path
		k := between(r, 3, 6)
		x := path + (2*(i%2)-1)*pathW/2 + r.IntN(7) - 3
		b.plant("pebble", art.Rock(r, k, k*0.7, between(r, -0.3, 0.3), stones[r.IntN(len(stones))]), x, between(r, 0.8, 0.95))
	}
	b.pebbles(9+r.IntN(7), append(stones, seiryu))
	if r.IntN(3) == 0 {
		b.plant("marimo", art.Marimo(r, between(r, 2.5, 4)), path+r.IntN(pathW+1)-pathW/2, 0.9)
	}
	if r.IntN(2) == 0 { // an air stone tucked in a back corner
		x := int(float64(W) * []float64{0.05, 0.95}[r.IntN(2)])
		it := b.plant("airstone", art.Rock(r, 6, 3.5, 0, palette.ID("slate")), x, 0.24)
		b.Stone = &[2]int{it.RootX, it.Y}
	}
}

func (b *builder) reef(density float64) {
	r, W := b.r, b.W
	rubble := []uint8{palette.ID("pumice"), palette.ID("crackle white"), palette.ID("stone"), palette.ID("coralline"), palette.ID("live rock")}
	b.sand(palette.ID("aragonite"), rubble)
	other := W - b.focal
	h := b.waterH

	// Back: two staggered rows of sea fans, staghorn and caulerpa.
	b.rows([]string{"seafan", "staghorn"}, []string{"caulerpa", "staghorn", "seafan"}, 30, 0.22, 0.5, density, b.shape())

	// Rock: low, wide islands at the thirds.
	rock := func(w, rh float64) art.Sprite { return art.LiveRock(r, w, rh, b.lean) }
	b.outcrop(b.focal, 1, rock)
	if r.IntN(10) < 6 {
		b.outcrop(other, 0.6, rock)
	}

	// Corals on the sand around and in front of the rock: three kinds per tank, one color each.
	coral := []string{"staghorn", "brain", "mushrooms", "zoanthids", "toadstool", "seafan"}
	r.Shuffle(len(coral), func(i, j int) { coral[i], coral[j] = coral[j], coral[i] })
	var looks [3][2]uint8
	for i := range looks {
		looks[i][0], looks[i][1] = b.colors(coral[i])
	}
	size := map[string]float64{"staghorn": 0.24, "brain": 0.11, "mushrooms": 0.11, "zoanthids": 0.1, "toadstool": 0.17, "seafan": 0.26}
	for i := range 3 + int(5*density) {
		k := coral[i%3]
		cx := b.focal
		if i%2 == 1 && r.IntN(3) > 0 {
			cx = other
		}
		x := cx + int(between(r, -0.6, 0.6)*h)
		b.plant(k, b.grow(k, h*size[k]*between(r, 0.8, 1.2), looks[i%3][0], looks[i%3][1]), x, between(r, 0.6, 0.76))
	}
	b.mossy(r.IntN(3))
	for range 2 + r.IntN(3) { // sea urchins on the open sand
		b.plant("urchin", art.Urchin(r, between(r, 2.5, 4), art.Pick(r, "urchin")), r.IntN(W), between(r, 0.62, 0.95))
	}

	// The anemone, if it falls on this screen.
	if ax := AnemoneX(b.seed, b.World) - b.X; ax >= 8 && ax < W-8 {
		b.plant("anemone", art.Anemone(r, h*between(r, 0.12, 0.16), art.Pick(r, "anemone")), ax, 0.66)
	}

	// Front: a couple of small colonies on the open sand, and rubble.
	for range 1 + int(density) {
		k := []string{"zoanthids", "mushrooms"}[r.IntN(2)]
		b.specimens(k, 2+r.IntN(2), r.IntN(W), h*0.12, 0.8, h*0.1)
	}
	if r.IntN(2) == 0 {
		b.plant("brain", art.Brain(r, h*between(r, 0.08, 0.11), art.Pick(r, "brain")), r.IntN(W), between(r, 0.8, 0.92))
	}
	b.pebbles(9+r.IntN(7), rubble)
}

// outcrop is a low, wide island of rock at cx: rocks side by side and front
// to back, never piled up, the back ones a little taller.
func (b *builder) outcrop(cx int, scale float64, rock func(w, h float64) art.Sprite) {
	r, h := b.r, b.waterH
	n := 3 + r.IntN(3)
	span := h * 0.95 * scale
	for i := range n {
		u := float64(i)/float64(n-1) - 0.5
		w := h * between(r, 0.28, 0.38) * scale * (1 - 0.4*math.Abs(u))
		rh, z := w*between(r, 0.55, 0.8), between(r, 0.48, 0.58)
		if i%2 == 1 {
			rh, z = rh*1.25, between(r, 0.32, 0.4)
		}
		b.plant("rock", rock(w, rh), cx+int(u*span), z)
	}
}

// twilight is a few hundred meters down: grey silt and basalt, black coral
// and sea pens fading into the blue, and glass sponges.
func (b *builder) twilight(density float64) {
	r, W, h := b.r, b.W, b.waterH
	basalt := palette.ID("basalt")
	stones := []uint8{basalt, palette.ID("slate"), palette.ID("stone")}
	b.sand(palette.ID("silt"), stones)
	other := W - b.focal
	b.rows([]string{"blackcoral", "seapen"}, []string{"sponge", "seapen"}, 32, 0.2, 0.5, density, b.shape())
	rock := func(w, rh float64) art.Sprite { return art.Rock(r, w, rh, b.lean, basalt) }
	b.outcrop(b.focal, 1, rock)
	if r.IntN(2) == 0 {
		b.outcrop(other, 0.6, rock)
	}
	b.specimens("sponge", 2, other, h*0.16, 0.55, h*0.22)
	b.specimens("seapen", 2, b.focal+sign(r)*int(h*0.6), h*0.12, 0.64, h*0.18)
	b.pebbles(8+r.IntN(6), stones)
}

// deep is where no sunlight reaches: dark silt, a field of hydrothermal vents
// with tube worms crowding their feet, and sea pens that glow.
func (b *builder) deep(density float64) {
	r, W, h := b.r, b.W, b.waterH
	basalt := palette.ID("basalt")
	stones := []uint8{basalt, palette.ID("lava"), palette.ID("slate")}
	b.sand(palette.ID("abyss silt"), stones)
	other := W - b.focal
	b.rows([]string{"seapen", "blackcoral"}, []string{"seapen"}, 40, 0.15, 0.4, density, b.shape())
	b.vents(b.focal, 1, basalt)
	if r.IntN(2) == 0 {
		b.vents(other, 0.6, basalt)
	} else {
		b.outcrop(other, 0.6, func(w, rh float64) art.Sprite { return art.Rock(r, w, rh, b.lean, basalt) })
	}
	b.specimens("seapen", 2+int(density), (b.focal+other)/2, h*0.14, 0.68, h*0.16)
	b.pebbles(6+r.IntN(5), stones)
}

// vents raises a field of hydrothermal chimneys at cx like a little mountain
// range: one tall peak, sometimes a lower second beside it, and short stubby
// ones falling away to either side, their feet buried in a low mound of
// rubble with tube worms crowding in front. The tall ones smoke.
func (b *builder) vents(cx int, scale float64, rubble uint8) {
	r, h := b.r, b.waterH*scale
	mat := palette.ID("lava")
	n := 4 + r.IntN(4)
	span := h * 0.09 * float64(n) // close enough that their feet touch
	peak := n / 2
	second := -1
	if r.IntN(2) == 0 {
		second = peak + sign(r)
	}
	for i := range n {
		u := float64(i)/float64(n-1) - 0.5
		vh, z := h*between(r, 0.12, 0.19)*(1-0.6*math.Abs(u)), between(r, 0.44, 0.52)
		switch i {
		case peak:
			vh, z = h*between(r, 0.28, 0.42), between(r, 0.36, 0.4)
		case second:
			vh, z = h*between(r, 0.18, 0.26), between(r, 0.38, 0.42)
		}
		k := len(b.attach)
		b.plant("vent", art.Vent(r, vh, mat), cx+int(u*span+between(r, -2, 2)), z)
		if (i == peak || i == second) && len(b.attach) > k {
			b.Vents = append(b.Vents, [2]int{b.attach[k].x, b.attach[k].y})
		}
	}
	for i := range 3 {
		w := span * between(r, 0.3, 0.42)
		b.plant("rock", art.Rock(r, w, w*between(r, 0.3, 0.42), b.lean, rubble), cx+int((float64(i)-1)*span*0.33), between(r, 0.55, 0.6))
	}
	b.specimens("tubeworms", 4, cx, span/4, 0.62, b.waterH*0.1*scale)
}

// sand lays the substrate band; it is always the first item.
func (b *builder) sand(mat uint8, pebbles []uint8) {
	b.sandMat = mat
	sub := art.Substrate(b.r, b.W, b.SandTop, mat, pebbles)
	b.subH = sub.C.H
	b.Items = append(b.Items, Item{Img: sub.Image(b.fog, b.murk*0.6), X: 0, Y: b.H - sub.C.H, Z: -1, Kind: "sand", RootY: b.H})
}

// LayerZ is the depth fish in each layer swim at, for finding the sand under them.
var LayerZ = [3]float64{0.1, 0.5, 0.85}

// Fog is the water color distant things fade toward.
func (t *Tank) Fog() color.RGBA { return palette.Mat(WaterMat(t.Theme))[palette.Base] }

// Murk is how much even the nearest things fade into the water: none near
// the surface, a lot in the deep, where it's dark and hard to see far.
func Murk(theme string) float64 { return map[string]float64{"twilight": 0.2, "deep": 0.45}[theme] }

// Render draws the tank into one image, standing still, for tests and contact sheets.
func (t *Tank) Render() *image.RGBA {
	out := image.NewRGBA(t.Water.Rect)
	draw.Draw(out, out.Rect, t.Water, image.Point{}, draw.Src)
	for _, it := range t.Items {
		draw.Draw(out, it.Img.Rect.Add(image.Pt(it.X, it.Y)), it.Img, image.Point{}, draw.Over)
	}
	return out
}

// water paints the sky above the waterline and the water below it. Each runs
// through its ramp with in-between colors added, every band cross-hatched
// into the next with ordered dithering.
func water(w, h, skyH int, r *palette.Ramp) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sky := palette.Mat(palette.ID("sky"))
	fill := func(y0, y1 int, stops []color.RGBA) {
		for y := y0; y < y1; y++ {
			pos := float64(y-y0) / float64(max(y1-y0-1, 1)) * float64(len(stops)-1)
			i := min(int(pos), len(stops)-2)
			for x := range w {
				c := stops[i]
				if art.Dither(x, y, pos-float64(i)) {
					c = stops[i+1]
				}
				img.SetRGBA(x, y, c)
			}
		}
	}
	fill(0, skyH, []color.RGBA{sky[palette.Base], mix(sky[palette.Base], sky[palette.Light]), sky[palette.Light], sky[palette.Highlight]})
	fill(skyH, h, []color.RGBA{
		r[palette.Light], mix(r[palette.Light], r[palette.Base]), r[palette.Base], mix(r[palette.Base], r[palette.Shade]),
		r[palette.Shade], mix(r[palette.Shade], r[palette.Deep]), r[palette.Deep],
	})
	return img
}

func mix(a, b color.RGBA) color.RGBA {
	return color.RGBA{uint8((int(a.R) + int(b.R)) / 2), uint8((int(a.G) + int(b.G)) / 2), uint8((int(a.B) + int(b.B)) / 2), 255}
}

// noise is smooth 1-D value noise in [-1, 1].
func noise(seed uint64, x float64) float64 {
	i := math.Floor(x)
	f := x - i
	a, b := hash(seed, int64(i)), hash(seed, int64(i)+1)
	f = f * f * (3 - 2*f)
	return a + (b-a)*f
}

// hash is splitmix64, mapped to [-1, 1].
func hash(seed uint64, i int64) float64 {
	z := seed + uint64(i)*0x9E3779B97F4A7C15
	z = (z ^ z>>30) * 0xBF58476D1CE4E5B9
	z = (z ^ z>>27) * 0x94D049BB133111EB
	z ^= z >> 31
	return float64(z>>11)/float64(1<<53)*2 - 1
}

func between(r *rand.Rand, lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }

func sign(r *rand.Rand) int {
	if r.IntN(2) == 0 {
		return -1
	}
	return 1
}

func cmpF(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
