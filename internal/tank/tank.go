// Package tank lays out one pane's aquarium from the seed: water, sand,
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
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Pane is a screen's canvas size, its left edge in the world, and the world's width.
type Pane struct{ W, H, X, World int }

type Item struct {
	Img          *image.RGBA
	X, Y         int     // top-left, in pane pixels
	Z            float64 // 0 at the back glass, 1 at the front: the draw order
	Kind         string
	RootX, RootY int     // where it is planted, in pane pixels
	Sway         float64 // how far its tip sways, in pixels
	OnSand       bool    // planted in the sand rather than on rock or wood
	Clipped      bool    // its generator drew past its canvas (an art bug)
}

type Tank struct {
	Pane
	Reef  bool
	Water *image.RGBA
	Items []Item  // back to front
	Stone *[2]int // where an air stone bubbles from, if there is one
	seed  uint64
}

// Reef picks the theme from the Tank setting; "random" lets the seed decide.
func Reef(setting string, seed uint64) bool {
	return setting == "reef" || setting == "random" && seed&1 == 1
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

func Build(seed uint64, reef bool, p Pane, density float64) *Tank {
	r := rand.New(rand.NewPCG(seed, uint64(int64(p.X))))
	wr := palette.Mat(palette.ID("fresh water"))
	if reef {
		wr = palette.Mat(palette.ID("reef water"))
	}
	t := &Tank{Pane: p, Reef: reef, Water: water(p.W, p.H, wr), seed: seed}
	b := builder{Tank: t, r: r, fog: wr[palette.Base], waterH: float64(p.H) * 0.85}
	if reef {
		b.reef(density)
	} else {
		b.freshwater(density)
	}
	slices.SortStableFunc(t.Items, func(a, b Item) int { return cmpF(a.Z, b.Z) })
	return t
}

type builder struct {
	*Tank
	r      *rand.Rand
	fog    color.RGBA
	waterH float64 // the height of open water, which sizes everything
	attach []anchor
}

// anchor is a ledge or fork on hardscape where a plant can be tied.
type anchor struct {
	x, y int
	z    float64
}

// plant puts s with its root in column x at depth z, nudged sideways to stay on screen.
func (b *builder) plant(kind string, s art.Sprite, x int, z float64) Item {
	x = min(max(x, s.RootX), b.W-(s.C.W-s.RootX))
	n := len(b.Items)
	it := b.place(kind, s, x, b.Ground(x, z), z)
	if len(b.Items) > n {
		b.Items[n].OnSand = true
		it.OnSand = true
	}
	return it
}

// AnemoneX is where the clownfishes' anemone sits in a reef world worldW pixels
// wide. The tank and the fish both need it, so it comes from the seed alone.
func AnemoneX(seed uint64, worldW int) int {
	return int(float64(worldW) * (0.2 + 0.3*(hash(seed, 77)+1)))
}

func (b *builder) place(kind string, s art.Sprite, x, y int, z float64) Item {
	fog := 0.0
	if z < 0.3 {
		fog = (0.3 - z) / 0.3 * 0.45
	}
	it := Item{Img: s.Image(b.fog, fog), X: x - s.RootX, Y: y - s.RootY, Z: z, Kind: kind, RootX: x, RootY: y,
		Sway: swayPerPixel[kind] * float64(s.C.H), Clipped: s.C.Clipped}
	if it.X < 0 || it.X+s.C.W > b.W {
		return it // wider than the screen: leave it out
	}
	b.Items = append(b.Items, it)
	for _, a := range s.Attach {
		b.attach = append(b.attach, anchor{it.X + a[0], it.Y + a[1], z + 0.01})
	}
	return it
}

func (b *builder) freshwater(density float64) {
	r, W := b.r, b.W
	sand := []string{"sand", "aquasoil"}[r.IntN(2)]
	sub := art.Substrate(r, W, b.SandTop, palette.ID(sand), []uint8{palette.ID("stone"), palette.ID("slate"), palette.ID("ochre"), palette.ID("pumice")})
	b.Items = append(b.Items, Item{Img: sub.Image(b.fog, 0), X: 0, Y: b.H - sub.C.H, Z: -1, Kind: "sand", RootY: b.H})

	// Hardscape: one focal point at a third of the screen, never the middle.
	focal := W / 3
	if r.IntN(2) == 0 {
		focal = W * 2 / 3
	}
	focal += int(between(r, -0.04, 0.04) * float64(W))
	var span int // how wide the hardscape group is
	if r.IntN(2) == 0 {
		// Iwagumi: a tall main stone and smaller ones around it, odd numbers in all.
		stone := palette.ID("seiryu")
		mw := b.waterH * between(r, 0.3, 0.45)
		b.plant("rock", art.Rock(r, mw, mw*between(r, 0.75, 1.15), stone), focal, 0.45)
		for i := range 2 + 2*r.IntN(2) {
			k := between(r, 0.35, 0.7)
			off := (float64(i/2)*0.6 + between(r, 0.5, 0.9)) * mw * float64(1-2*(i%2))
			b.plant("rock", art.Rock(r, mw*k, mw*k*between(r, 0.6, 1), stone), focal+int(off), between(r, 0.3, 0.75))
		}
		span = int(mw * 1.6)
	} else {
		wood := palette.ID([]string{"driftwood", "deadwood"}[r.IntN(2)])
		it := b.plant("wood", art.Wood(r, b.waterH*between(r, 0.45, 0.65), wood), focal, 0.4)
		for range 1 + r.IntN(2) {
			k := b.waterH * between(r, 0.08, 0.14)
			b.plant("rock", art.Rock(r, k, k*0.8, palette.ID("seiryu")), focal+int(between(r, -0.5, 0.5)*float64(it.Img.Rect.Dx())), between(r, 0.5, 0.7))
		}
		span = it.Img.Rect.Dx() / 2
	}

	// Back row: grass and stems along the back glass, in runs of the same plant,
	// shaped either as a U (tall at the sides) or a slope down from behind the focal point.
	shape := func(u float64) float64 { return math.Pow(math.Abs(2*u-1), 1.2) }
	if r.IntN(2) == 0 {
		uf := float64(focal) / float64(W)
		shape = func(u float64) float64 { return 1 - math.Abs(u-uf)/max(uf, 1-uf) }
	}
	n := max(3, int(float64(W)/26*density))
	stems := r.IntN(2) == 0
	for i := range n {
		if r.IntN(10) < 3 {
			stems = !stems
		}
		if r.IntN(5) == 0 {
			continue // a gap, so the back isn't a wall
		}
		u := (float64(i) + 0.5 + between(r, -0.4, 0.4)) / float64(n)
		x := int(u * float64(W))
		h := b.waterH * (0.3 + 0.55*shape(u)) * between(r, 0.85, 1.1)
		if stems {
			b.plant("stem", art.StemPlant(r, h), x, between(r, 0, 0.12))
		} else {
			b.plant("vallisneria", art.Vallisneria(r, h), x, between(r, 0, 0.12))
		}
	}

	// Middle: swords and crypts flanking the hardscape and at the other third.
	for i := range max(1, int(math.Round(3*density))) {
		x := focal + int(float64(1-2*(i%2))*(float64(span)/2+between(r, 4, 18)))
		if i == 2 {
			x = W - focal
		}
		if r.IntN(3) > 0 {
			b.plant("sword", art.Sword(r, b.waterH*between(r, 0.3, 0.5)), x, between(r, 0.35, 0.6))
		} else {
			b.plant("crypt", art.Crypt(r, b.waterH*between(r, 0.12, 0.2)), x, between(r, 0.4, 0.65))
		}
	}

	// Plants tied to the hardscape.
	r.Shuffle(len(b.attach), func(i, j int) { b.attach[i], b.attach[j] = b.attach[j], b.attach[i] })
	for _, a := range b.attach[:min(len(b.attach), 1+int(2*density))] {
		switch k := r.IntN(10); {
		case k < 4:
			b.place("fern", art.JavaFern(r, b.waterH*between(r, 0.12, 0.2)), a.x, a.y, a.z)
		case k < 7:
			b.place("anubias", art.Anubias(r, b.waterH*between(r, 0.08, 0.12)), a.x, a.y, a.z)
		default:
			b.place("moss", art.Moss(r, b.waterH*between(r, 0.08, 0.14)), a.x, a.y, a.z)
		}
	}

	// Front: carpet patches, moss balls and pebbles.
	for range max(1, int(math.Round(2*density))) {
		cx := r.IntN(W)
		for range 4 + int(float64(r.IntN(6))*density) {
			b.plant("hairgrass", art.Hairgrass(r, b.waterH*between(r, 0.04, 0.08)), cx+int(between(r, -0.06, 0.06)*float64(W)), between(r, 0.75, 0.95))
		}
	}
	for range r.IntN(3) {
		b.plant("marimo", art.Marimo(r, between(r, 2.5, 4.5)), r.IntN(W), between(r, 0.8, 0.95))
	}
	if r.IntN(2) == 0 { // an air stone, away from the focal point
		it := b.plant("airstone", art.Rock(r, 6, 3.5, palette.ID("slate")), W-focal+int(between(r, -0.1, 0.1)*float64(W)), between(r, 0.5, 0.7))
		b.Stone = &[2]int{it.RootX, it.Y}
	}
	for range 2 + r.IntN(3) {
		k := between(r, 4, 8)
		b.plant("pebble", art.Rock(r, k, k*0.7, palette.ID([]string{"seiryu", "stone", "slate"}[r.IntN(3)])), r.IntN(W), between(r, 0.7, 0.95))
	}
}

func (b *builder) reef(density float64) {
	r, W := b.r, b.W
	sub := art.Substrate(r, W, b.SandTop, palette.ID("aragonite"), []uint8{palette.ID("pumice"), palette.ID("crackle white"), palette.ID("stone"), palette.ID("coralline")})
	b.Items = append(b.Items, Item{Img: sub.Image(b.fog, 0), X: 0, Y: b.H - sub.C.H, Z: -1, Kind: "sand", RootY: b.H})

	// Rockwork: a pile at the focal third, sometimes a smaller one at the other.
	focal := W / 3
	if r.IntN(2) == 0 {
		focal = W * 2 / 3
	}
	piles := []int{focal}
	if r.IntN(2) == 0 {
		piles = append(piles, W-focal)
	}
	for pi, px := range piles {
		scale := []float64{1, 0.6}[pi]
		bw := b.waterH * between(r, 0.26, 0.36) * scale
		n := 2 + r.IntN(3)
		x := float64(px) - float64(n-1)*bw*0.4
		arch := r.IntN(2) == 0
		var bases []Item
		for i := range n {
			if arch && i == n/2 {
				x += bw * 0.6 // a gap for the arch to span
			}
			bases = append(bases, b.plant("rock", art.LiveRock(r, bw*between(r, 0.8, 1.2), bw*between(r, 0.7, 1.05)), int(x), between(r, 0.4, 0.55)))
			x += bw * 0.8
		}
		if arch {
			left, right := bases[n/2-1], bases[n/2]
			span := float64(right.RootX-left.RootX) * 0.9
			b.place("rock", art.LiveRock(r, span, bw*0.4), (left.RootX+right.RootX)/2, max(left.Y, right.Y)+int(bw*0.25), 0.56)
		}
		// smaller rocks stacked on the highest ledges
		for range 2 + r.IntN(3) {
			if len(b.attach) == 0 {
				break
			}
			a := b.attach[r.IntN(len(b.attach))]
			k := bw * between(r, 0.45, 0.7)
			b.place("rock", art.LiveRock(r, k, k*0.75), a.x, a.y+2, a.z+0.02)
		}
	}

	// Corals on the rock.
	r.Shuffle(len(b.attach), func(i, j int) { b.attach[i], b.attach[j] = b.attach[j], b.attach[i] })
	for _, a := range b.attach[:min(len(b.attach), 4+int(6*density))] {
		switch k := r.IntN(20); {
		case k < 5:
			b.place("staghorn", art.Staghorn(r, b.waterH*between(r, 0.16, 0.28)), a.x, a.y, a.z)
		case k < 8:
			b.place("brain", art.Brain(r, b.waterH*between(r, 0.08, 0.13)), a.x, a.y, a.z)
		case k < 11:
			b.place("mushrooms", art.Mushrooms(r, b.waterH*between(r, 0.08, 0.13)), a.x, a.y, a.z)
		case k < 15:
			b.place("zoanthids", art.Zoanthids(r, b.waterH*between(r, 0.07, 0.12)), a.x, a.y, a.z)
		case k < 18:
			b.place("toadstool", art.Toadstool(r, b.waterH*between(r, 0.12, 0.2)), a.x, a.y, a.z)
		default:
			b.place("seafan", art.SeaFan(r, b.waterH*between(r, 0.18, 0.3)), a.x, a.y, a.z)
		}
	}

	// Back: sea fans, caulerpa and staghorn along the back glass, with gaps.
	n := max(2, int(float64(W)/32*density))
	for i := range n {
		if r.IntN(4) == 0 {
			continue
		}
		x := int((float64(i) + 0.5 + between(r, -0.4, 0.4)) / float64(n) * float64(W))
		z := between(r, 0, 0.15)
		switch r.IntN(3) {
		case 0:
			b.plant("seafan", art.SeaFan(r, b.waterH*between(r, 0.35, 0.6)), x, z)
		case 1:
			b.plant("caulerpa", art.Caulerpa(r, b.waterH*between(r, 0.15, 0.3)), x, z)
		default:
			b.plant("staghorn", art.Staghorn(r, b.waterH*between(r, 0.25, 0.4)), x, z)
		}
	}

	// The anemone, if it falls on this screen.
	if ax := AnemoneX(b.seed, b.World) - b.X; ax >= 8 && ax < W-8 {
		b.plant("anemone", art.Anemone(r, b.waterH*between(r, 0.12, 0.16)), ax, 0.65)
	}

	// Front: rubble topped with zoanthids or mushrooms, and the odd brain coral on the sand.
	for range 1 + int(2*density) {
		k := between(r, 5, 9)
		z := between(r, 0.75, 0.95)
		it := b.plant("pebble", art.LiveRock(r, k, k*0.6), r.IntN(W), z)
		if r.IntN(2) == 0 {
			b.place("zoanthids", art.Zoanthids(r, k*1.2), it.RootX, it.Y+2, z+0.01)
		} else {
			b.place("mushrooms", art.Mushrooms(r, k*1.2), it.RootX, it.Y+2, z+0.01)
		}
	}
	if r.IntN(2) == 0 {
		b.plant("brain", art.Brain(r, b.waterH*between(r, 0.07, 0.1)), r.IntN(W), between(r, 0.8, 0.95))
	}
}

// LayerZ is the depth fish in each layer swim at, for finding the sand under them.
var LayerZ = [3]float64{0.1, 0.5, 0.85}

// Fog is the water color distant things fade toward.
func (t *Tank) Fog() color.RGBA {
	if t.Reef {
		return palette.Mat(palette.ID("reef water"))[palette.Base]
	}
	return palette.Mat(palette.ID("fresh water"))[palette.Base]
}

// Render draws the tank into one image, for tests and contact sheets.
func (t *Tank) Render() *image.RGBA {
	out := image.NewRGBA(t.Water.Rect)
	draw.Draw(out, out.Rect, t.Water, image.Point{}, draw.Src)
	for _, it := range t.Items {
		draw.Draw(out, it.Img.Rect.Add(image.Pt(it.X, it.Y)), it.Img, image.Point{}, draw.Over)
	}
	return out
}

// water fills w×h with the ramp from light at the surface to deep at the
// floor: flat bands of each color with a dithered seam between them.
func water(w, h int, r *palette.Ramp) *image.RGBA {
	stops := []color.RGBA{r[palette.Light], r[palette.Base], r[palette.Shade], r[palette.Deep]}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		pos := float64(y) / float64(max(h-1, 1)) * float64(len(stops)-1)
		i := min(int(pos), len(stops)-2)
		mix := min(1, max(0, (pos-float64(i)-0.5)*2+0.5)) // the middle half of each band dithers, the rest is flat
		for x := range w {
			c := stops[i]
			if art.Dither(x, y, mix) {
				c = stops[i+1]
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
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

func cmpF(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
