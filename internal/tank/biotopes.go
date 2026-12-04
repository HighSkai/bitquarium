package tank

import (
	"image"
	"image/color"
	"math"

	"github.com/HighSkai/bitquarium/internal/art"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// blackwater is a flooded Amazon forest: tea-brown water, a few swords, big
// sunken branches, drifts of fallen leaves, and the trunks of the drowned
// forest standing up out of the water, roots trailing from their branches.
func (b *builder) blackwater(density float64) {
	r, W, h := b.r, b.W, b.waterH
	stones := []uint8{palette.ID("stone"), palette.ID("ochre")}
	b.sand(palette.ID("sand"), stones)
	other := W - b.focal
	b.rows([]string{"sword", "vallisneria"}, []string{"sword"}, 34, 0.3, 0.65, density*0.6, b.shape())
	wood := palette.ID("driftwood")
	b.plant("wood", art.Wood(r, h*between(r, 0.55, 0.7), wood), b.focal, 0.4)
	b.plant("wood", art.Wood(r, h*between(r, 0.3, 0.42), wood), other, 0.46)
	for range 1 + r.IntN(2) {
		x, z := r.IntN(W), between(r, 0.2, 0.32)
		n := len(b.Items)
		b.plant("tree", art.FloodedTree(r, float64(b.Ground(x, z))+4, wood), x, z)
		if len(b.Items) > n {
			b.Items[n].Emerges = true
		}
	}
	b.specimens("sword", 2, other+sign(r)*int(h*0.4), h*0.3, 0.5, h*0.32)
	for range 8 + r.IntN(5) {
		b.plant("litter", art.Litter(r, between(r, 18, 40)), r.IntN(W), between(r, 0.55, 0.97))
	}
	b.pebbles(4+r.IntN(4), stones)
}

// kelp is a cold-water kelp forest: kelp from the back of the tank right up
// to the surface and a few strands nearer, boulders, sea stars and purple
// urchins, and red algae, gorgonians and strawberry anemones on the sand.
func (b *builder) kelp(density float64) {
	r, W, h := b.r, b.W, b.waterH
	stone, slate := palette.ID("stone"), palette.ID("slate")
	stones := []uint8{stone, slate, palette.ID("ochre")}
	b.sand(palette.ID("sand"), stones)
	other := W - b.focal
	b.rows([]string{"kelp"}, []string{"kelp"}, 20, 0.8, 1, density, b.shape())
	rock := func(w, rh float64) art.Sprite { return art.Rock(r, w, rh, b.lean, stones[r.IntN(2)]) }
	b.outcrop(b.focal, 1, rock)
	if r.IntN(2) == 0 {
		b.outcrop(other, 0.6, rock)
	}
	for i := range 2 + r.IntN(2) + int(density) { // nearer strands either side of the rock, reaching the surface too
		x := b.focal + (2*(i%2)-1)*int(h*between(r, 0.55, 1))
		z := between(r, 0.3, 0.42)
		b.plant("kelp", art.Kelp(r, float64(b.Ground(x, z)-b.SkyH)*between(r, 0.8, 0.95), art.Pick(r, "kelp")), x, z)
	}
	b.specimens("seafan", 2, other, h*0.2, 0.58, h*0.2)
	b.specimens("red algae", 3, b.focal+sign(r)*int(h*0.7), h*0.12, 0.7, h*0.12)
	strawberry := []uint8{palette.ID("coral"), palette.ID("hot pink")}
	for range 1 + r.IntN(3) {
		b.plant("anemone", art.Anemone(r, h*between(r, 0.05, 0.07), strawberry[r.IntN(2)]), r.IntN(W), between(r, 0.62, 0.9))
	}
	b.critters(palette.ID("purple"))
	b.pebbles(8+r.IntN(6), stones)
}

// ice is under the sea ice: pale light through the roof, grey silt and
// gravel, short kelp, sponges and soft corals, white anemones, sea stars and
// green urchins.
func (b *builder) ice(density float64) {
	r, W, h := b.r, b.W, b.waterH
	stones := []uint8{palette.ID("stone"), palette.ID("slate"), palette.ID("basalt")}
	b.sand(palette.ID("silt"), stones)
	other := W - b.focal
	b.rows([]string{"kelp", "seapen"}, []string{"sponge", "kelp"}, 30, 0.2, 0.5, density, b.shape())
	b.outcrop(b.focal, 1, func(w, rh float64) art.Sprite { return art.Rock(r, w, rh, b.lean, stones[r.IntN(2)]) })
	b.specimens("sponge", 2, other, h*0.16, 0.55, h*0.2)
	white := []uint8{palette.ID("porcelain"), palette.ID("crackle white")}
	for range 2 + r.IntN(2) {
		b.plant("anemone", art.Anemone(r, h*between(r, 0.08, 0.12), white[r.IntN(2)]), r.IntN(W), between(r, 0.6, 0.85))
	}
	b.critters(palette.ID("olive green"))
	b.pebbles(8+r.IntN(6), stones)
}

// wreck is a ship gone down on a warm reef: the broken hull across the focal
// point with coral taking hold on its deck, barrels and an anchor strewn
// about, and a few corals on the open sand.
func (b *builder) wreck(density float64) {
	r, W, h := b.r, b.W, b.waterH
	rubble := []uint8{palette.ID("pumice"), palette.ID("stone"), palette.ID("live rock")}
	b.sand(palette.ID([]string{"aragonite", "sand"}[r.IntN(2)]), rubble)
	other := W - b.focal
	b.rows([]string{"seafan", "caulerpa"}, []string{"caulerpa", "seafan"}, 34, 0.18, 0.42, density, b.shape())
	wood := palette.ID("ship wood")
	n := len(b.attach)
	b.plant("wreck", art.Wreck(r, h*between(r, 1, 1.3), wood, b.sandMat), b.focal, 0.42)
	deck := b.attach[n:]
	r.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	for _, a := range deck[:min(len(deck), 2+int(2*density))] { // coral taking hold on the deck
		k := []string{"zoanthids", "mushrooms", "seafan"}[r.IntN(3)]
		mat, mat2 := b.colors(k)
		b.place(k, b.grow(k, h*between(r, 0.06, 0.1), mat, mat2), a.x, a.y, a.z)
	}
	hoops := []uint8{palette.ID("slate"), palette.ID("rust")}
	for range 2 + r.IntN(2) {
		x := b.focal + sign(r)*int(h*between(r, 0.5, 0.8))
		b.plant("barrel", art.Barrel(r, h*between(r, 0.07, 0.1), wood, hoops[r.IntN(2)]), x, between(r, 0.5, 0.7))
	}
	b.plant("anchor", art.Anchor(r, h*between(r, 0.2, 0.28), hoops[r.IntN(2)]), other, 0.6)
	for range 2 + int(2*density) {
		k := []string{"brain", "zoanthids", "seafan"}[r.IntN(3)]
		mat, mat2 := b.colors(k)
		b.plant(k, b.grow(k, h*between(r, 0.08, 0.14), mat, mat2), other+int(between(r, -0.5, 0.5)*h), between(r, 0.62, 0.8))
	}
	for range 1 + r.IntN(2) {
		b.plant("urchin", art.Urchin(r, between(r, 2.5, 4), art.Pick(r, "urchin")), r.IntN(W), between(r, 0.62, 0.95))
	}
	b.pebbles(6+r.IntN(5), rubble)
}

// critters scatters sea stars and urchins of one color over the open sand.
func (b *builder) critters(urchin uint8) {
	r, W := b.r, b.W
	for range 2 + r.IntN(3) {
		b.plant("seastar", art.SeaStar(r, between(r, 3, 5), art.Pick(r, "seastar")), r.IntN(W), between(r, 0.6, 0.95))
	}
	for range 2 + r.IntN(3) {
		b.plant("urchin", art.Urchin(r, between(r, 2.5, 4), urchin), r.IntN(W), between(r, 0.6, 0.95))
	}
}

// chest sets the treasure chest on the sand in column x, just in front of the
// midground, with its open frame ready for when the lid lifts.
func (b *builder) chest(x int) {
	const z = 0.72
	frames := art.Chest(b.r, b.waterH*0.0135, b.sandMat)
	n := len(b.Items)
	it := b.plant("chest", frames[0], x, z)
	if len(b.Items) == n {
		return
	}
	b.Items[n].Open = frames[1].Image(b.fog, b.fogAt(z))
	m := frames[0].Attach[0]
	b.Chest = &Chest{X: it.X + m[0], Y: it.Y + m[1], Floor: it.RootY, Z: z}
}

// freeze roofs the tank with sea ice, lit from above, with a ragged
// underside and here and there an icicle. Its shape comes from world x, so it
// runs on unbroken across bezels.
func freeze(img *image.RGBA, skyH int, seed uint64, px int, water *palette.Ramp) {
	ice := palette.Mat(palette.ID("ice"))
	stops := []color.RGBA{ice[palette.Highlight], ice[palette.Light], ice[palette.Base]}
	icicle := func(wx int) int { // how far an icicle hangs below the ice at world column wx
		if hash(seed^0x1C1C1E, int64(wx)) < 0.95 {
			return 0
		}
		return 3 + int(2.5*(hash(seed^0x1C1C1F, int64(wx))+1))
	}
	for x := range img.Rect.Dx() {
		wx := px + x
		under := skyH - 2 + int(math.Round(1.5*noise(seed^0x1CE, float64(wx)/9)+noise(seed^0x1CF, float64(wx)/3)))
		under += max(icicle(wx), icicle(wx-1)-3, icicle(wx+1)-3, 0)
		for y := 0; y <= under; y++ {
			u := float64(y) / float64(max(under, 1)) * float64(len(stops)-1)
			i := min(int(u), len(stops)-2)
			c := stops[i]
			if art.Dither(x, y, u-float64(i)) {
				c = stops[i+1]
			}
			if y == under {
				c = ice[palette.Highlight] // the underside catches the light
			}
			img.SetRGBA(x, y, c)
		}
		img.SetRGBA(x, under+1, ice[palette.Deep]) // and a dark edge sets it off from the water
		for y := under + 2; y < skyH; y++ {
			img.SetRGBA(x, y, water[palette.Light])
		}
	}
}
