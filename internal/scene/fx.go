package scene

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/HighSkai/bitquarium/internal/art"
	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/sim"
	"github.com/HighSkai/bitquarium/internal/tank"
)

// fx is this screen's atmosphere: clouds, bubbles, drifting specks, light
// rays and the rippling waterline. It is local to the pane; nothing here
// crosses bezels.
type fx struct {
	r          *rand.Rand
	w, h, skyH int
	px         int         // the pane's left edge in the world, so the waterline runs on across bezels
	water      *image.RGBA // sky and water, for the waterline's background
	speed      float64
	stone      *[2]int
	stoneRate  float64 // air-stone bubbles per second
	pearls     [][2]int
	pearlEvery float64 // seconds between pearls from one spot, on average
	carry      float64 // fractional bubbles owed by the air stone

	bubbles    []bubble
	gushes     []bubble    // from the treasure chest, drawn just in front of it
	gush       float64     // seconds left of the chest's gush
	chest      *tank.Chest // where it gushes from
	coins      []coin
	coin       [2]*ebiten.Image // face on and edge on, flickering as it tumbles
	frozen     bool             // under the ice: no sky, no waterline
	tint       *ebiten.Image    // the water's murk, washed over everything below the surface, top to bottom
	tintA      float32
	tintC      color.RGBA   // its color at the surface
	dry, wet   []color.RGBA // what rises out of the water through the waterline band, as it is and tinted; nil if nothing
	motes      []mote
	wakes      []wake
	smoke      []wake   // puffs rising from a deep-sea vent
	vents      [][2]int // where they rise from
	puff       *ebiten.Image
	glowDot    *ebiten.Image
	rayDim     float64 // 0 means full strength
	rays       []ray
	surface    *ebiten.Image // the waterline band, redrawn each frame
	surfacePix []byte
	hi, lo     color.RGBA
	clouds     []cloud
	bubble     [4]*ebiten.Image // radius 1, 2, 3 and a popping ring
	dot        *ebiten.Image
	speck      color.RGBA
}

type bubble struct {
	x, y, vy, phase, amp float64
	size, pop            int // pop counts down the frames of the burst
}

// mote is a drifting speck; in the deep some of them glow and twinkle.
type mote struct {
	x, y, vx, vy float64
	glow         bool
	phase        float64
}

// coin is one tossed out of the treasure chest: it tumbles through the water
// to floor, lies there a while, and fades; life runs from 1 down to 0.
type coin struct{ x, y, vx, vy, floor, spin, life float64 }

// wake is a fleck of stirred water left behind a swimming fish; life runs from 1 down to 0.
type wake struct{ x, y, vx, life float64 }

type ray struct {
	img          *ebiten.Image
	x, phase, hz float64
}

type cloud struct {
	img      *ebiten.Image
	x, y, vx float64
}

func newFX(seed uint64, t *tank.Tank, bubbles string, speed float64) *fx {
	r := rand.New(rand.NewPCG(seed, 0xB0BB1E^uint64(int64(t.X))))
	water := palette.Mat(tank.WaterMat(t.Theme))
	deep := tank.Deep(t.Theme)
	if deep {
		bubbles = "off" // no air down here
	}
	f := &fx{r: r, w: t.W, h: t.H, skyH: t.SkyH, px: t.X, water: t.Water, speed: speed, stone: t.Stone, speck: water[palette.Highlight], frozen: t.Theme == "ice"}
	switch bubbles {
	case "some":
		f.stoneRate, f.pearls, f.pearlEvery = 3, t.Pearls(r, 6), 5
	case "lots":
		f.stoneRate, f.pearls, f.pearlEvery = 8, t.Pearls(r, 14), 3
	}
	hi, lo := water[palette.Highlight], water[palette.Light]
	glint := palette.Mat(palette.ID("porcelain"))[palette.Highlight]
	f.bubble = [4]*ebiten.Image{
		pixels(1, "h", hi, glint, lo),
		pixels(2, "gh"+"hl", hi, glint, lo),
		pixels(3, ".g."+"h.h"+".l.", hi, glint, lo),
		pixels(3, "h.h"+"..."+"h.h", hi, glint, lo),
	}
	f.dot = pixels(1, "h", f.speck, glint, lo)
	gold := palette.Mat(palette.ID("gold"))
	f.coin = [2]*ebiten.Image{pixels(2, "hl..", gold[palette.Highlight], glint, gold[palette.Shade]), pixels(2, "g...", gold[palette.Highlight], glint, gold[palette.Shade])}

	// drifting specks, about one per 3,000 pixels of water; in the deep, more,
	// sinking as marine snow, and some of them glowing
	n, sink := t.W*t.H/3000, 0.0
	if deep {
		n, sink = t.W*t.H/1300, 2
	}
	for range n {
		f.motes = append(f.motes, mote{r.Float64() * float64(t.W), float64(t.SkyH) + r.Float64()*float64(t.H-t.SkyH),
			(r.Float64() - 0.5) * 2, r.Float64()*1.5 - 0.5 + sink*r.Float64(), deep && r.IntN(7) == 0, r.Float64() * 6})
	}
	glow := palette.Mat(palette.ID("glow cyan"))[palette.Highlight]
	f.glowDot = pixels(1, "h", glow, glow, glow)
	f.vents = t.Vents
	smoke := palette.Mat(palette.ID("stone"))
	f.puff = pixels(3, ".l."+"lhl"+".l.", smoke[palette.Base], glint, smoke[palette.Shade])

	// a few small clouds drifting across the sky, if there is any sky
	clouds := (2 + r.IntN(3)) * min(t.SkyH, 1)
	if f.frozen {
		clouds = 0
	}
	for range clouds {
		s := art.Cloud(r, 12+r.Float64()*18, t.SkyH-3)
		img := s.Image(color.RGBA{}, 0)
		f.clouds = append(f.clouds, cloud{ebiten.NewImageFromImage(img), r.Float64() * float64(t.W),
			1 + r.Float64()*float64(max(0, t.SkyH-img.Rect.Dy()-3)), (0.8 + r.Float64()*1.6) * float64(sign(r))})
	}

	// light rays: slanted, dithered beams that fade toward the sand; faint and
	// few in the twilight zone, and none at all in the deep
	rays := 3 + r.IntN(4)
	switch t.Theme {
	case "twilight":
		rays, f.rayDim = 2, 0.4
	case "deep":
		rays = 0
	case "ice":
		f.rayDim = 0.3 // through the ice
	}
	for range rays {
		bw := 5 + r.IntN(12)
		length := int(float64(t.H) * (0.55 + 0.3*r.Float64()))
		slant := 0.18 + 0.1*r.Float64()
		img := image.NewRGBA(image.Rect(0, 0, bw+int(slant*float64(length))+1, length))
		for y := range length {
			fade := math.Pow(1-float64(y)/float64(length), 1.3)
			for x := range bw {
				edge := 1 - math.Abs(float64(x)/float64(bw-1)*2-1)
				if art.Dither(x, y, fade*math.Sqrt(edge)*0.85) {
					img.SetRGBA(x+int(slant*float64(y)), y, hi)
				}
			}
		}
		f.rays = append(f.rays, ray{ebiten.NewImageFromImage(img), r.Float64() * float64(t.W), r.Float64() * 6, 0.05 + 0.1*r.Float64()})
	}

	if top, bottom, ta := tint(t.Theme); ta > 0 {
		img := image.NewRGBA(image.Rect(0, 0, 1, 2))
		img.SetRGBA(0, 0, top)
		img.SetRGBA(0, 1, bottom)
		f.tint, f.tintA, f.tintC = ebiten.NewImageFromImage(img), float32(ta), top
		lo = blend(lo, top, ta) // the waterline band is the same murky water
	}
	f.hi, f.lo = hi, lo
	f.surface = ebiten.NewImage(t.W, surfaceRows)
	f.surfacePix = make([]byte, 4*t.W*surfaceRows)
	return f
}

func sign(r *rand.Rand) int {
	if r.IntN(2) == 0 {
		return -1
	}
	return 1
}

// tint is a wash of color over everything below the surface, from the
// waterline down, and how strong, so the fish swim in the water rather than
// in front of it. Every tank has some: a soft one in clear water, a little
// color in the reef, and a heavier one where the water is murky, dark or
// under the ice.
func tint(theme string) (top, bottom color.RGBA, strength float64) {
	water := func(name string, slot uint8) color.RGBA { return palette.Mat(palette.ID(name))[slot] }
	switch theme {
	case "fresh":
		return water("fresh water", palette.Base), water("fresh water", palette.Base), 0.07
	case "reef": // turquoise near the light, going violet toward the sand
		return water("reef water", palette.Light), water("violet", palette.Base), 0.08
	case "kelp":
		return water("kelp water", palette.Base), water("kelp water", palette.Base), 0.1
	case "wreck":
		return water("wreck water", palette.Base), water("wreck water", palette.Base), 0.08
	case "blackwater":
		return water("blackwater", palette.Base), water("blackwater", palette.Base), 0.28
	case "twilight":
		return water("twilight water", palette.Base), water("twilight water", palette.Base), 0.2
	case "deep":
		return water("abyss water", palette.Base), water("abyss water", palette.Base), 0.16
	case "ice":
		return water("ice", palette.Light), water("ice", palette.Light), 0.22
	}
	return color.RGBA{}, color.RGBA{}, 0
}

// blend moves a toward b by t.
func blend(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), a.A}
}

// drawTint washes everything under the surface with the water's murk.
func (f *fx) drawTint(screen *ebiten.Image) {
	if f.tint == nil {
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(f.w), float64(f.h-f.skyH)/2)
	op.GeoM.Translate(0, float64(f.skyH))
	op.ColorScale.ScaleAlpha(f.tintA)
	op.Filter = ebiten.FilterLinear // shading from its top color to its bottom one
	screen.DrawImage(f.tint, &op)
}

// pixels makes a tiny n×n sprite from a pattern: h highlight, g glint, l light, . clear.
func pixels(n int, pattern string, h, g, l color.RGBA) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for i, ch := range pattern {
		c := map[rune]color.RGBA{'h': h, 'g': g, 'l': l}[ch]
		img.SetRGBA(i%n, i/n, c)
	}
	return ebiten.NewImageFromImage(img)
}

// emit releases one bubble of the given size at (x, y).
func (f *fx) emit(x, y float64, size int) { f.bubbles = append(f.bubbles, f.bubbleAt(x, y, size)) }

func (f *fx) bubbleAt(x, y float64, size int) bubble {
	return bubble{x: x, y: y, vy: -4 - f.r.Float64()*4, phase: f.r.Float64() * 6, amp: 0.4 + f.r.Float64()*0.8, size: size}
}

// spill is the chest's lid lifting: a gush of bubbles for a second or so, if
// bubbles are on, and a few coins tossed out onto the sand.
func (f *fx) spill(c *tank.Chest, bubbles bool) {
	f.chest = c
	if bubbles {
		f.gush = 1.2
	}
	for range 3 + f.r.IntN(4) {
		f.coins = append(f.coins, coin{x: float64(c.X) + f.r.Float64()*4 - 2, y: float64(c.Y), vx: (f.r.Float64()*2 - 1) * 14,
			vy: -14 - f.r.Float64()*10, floor: float64(c.Floor + 1 + f.r.IntN(4)), life: 1})
	}
}

func (f *fx) update() {
	dt := 1.0 / sim.TPS * f.speed
	if f.stone != nil && f.stoneRate > 0 {
		for f.carry += f.stoneRate * dt; f.carry >= 1; f.carry-- {
			f.emit(float64(f.stone[0])+f.r.Float64()*2-1, float64(f.stone[1]), 1+f.r.IntN(3))
		}
	}
	for _, p := range f.pearls {
		if f.r.Float64() < dt/f.pearlEvery {
			f.emit(float64(p[0]), float64(p[1]), 1)
		}
	}
	if f.gush > 0 {
		f.gush -= dt
		if f.r.Float64() < 25*dt {
			f.gushes = append(f.gushes, f.bubbleAt(float64(f.chest.X)+f.r.Float64()*10-5, float64(f.chest.Y)-1, 1+f.r.IntN(3)))
		}
	}
	f.bubbles, f.gushes = f.rise(f.bubbles, dt), f.rise(f.gushes, dt)
	kept := f.coins[:0]
	for _, c := range f.coins {
		if c.y < c.floor { // tumbling down through the water
			c.vy = min(c.vy+35*dt, 25)
			c.vx *= 1 - dt
			c.x += c.vx * dt
			c.y = min(c.floor, c.y+c.vy*dt)
			c.spin += dt * 10
		} else if c.life -= dt / 5; c.life <= 0 {
			continue
		}
		kept = append(kept, c)
	}
	f.coins = kept
	stirred := f.wakes[:0]
	for _, w := range f.wakes {
		w.x += w.vx * dt
		w.y -= dt // drifting up a little
		if w.life -= dt / 0.9; w.life > 0 {
			stirred = append(stirred, w)
		}
	}
	f.wakes = stirred
	for _, v := range f.vents {
		if f.r.IntN(8) == 0 {
			f.smoke = append(f.smoke, wake{float64(v[0]) + f.r.Float64()*2 - 1, float64(v[1]), f.r.Float64() - 0.5, 1})
		}
	}
	risen := f.smoke[:0]
	for _, p := range f.smoke {
		p.x += p.vx * dt
		p.y -= 9 * dt
		if p.life -= dt / 5; p.life > 0 {
			risen = append(risen, p)
		}
	}
	f.smoke = risen
	for i := range f.motes {
		m := &f.motes[i]
		m.phase += dt * 2
		m.vx += (f.r.Float64() - 0.5) * 0.3
		m.vx = max(-2, min(2, m.vx))
		m.x = math.Mod(m.x+m.vx*dt+float64(f.w), float64(f.w))
		water := float64(f.h - f.skyH)
		m.y = float64(f.skyH) + math.Mod(m.y-float64(f.skyH)+m.vy*dt+water, water)
	}
	for i := range f.clouds {
		c := &f.clouds[i]
		w := float64(c.img.Bounds().Dx())
		span := float64(f.w) + w // wrap round with room to slide fully off either side
		c.x = math.Mod(c.x+w+c.vx*dt+span, span) - w
	}
}

// rise floats bubbles up a step, bursting them at the surface.
func (f *fx) rise(bs []bubble, dt float64) []bubble {
	live := bs[:0]
	for _, b := range bs {
		switch {
		case b.pop > 0:
			b.pop--
		case b.y <= float64(f.skyH)+1:
			b.pop = 6 // burst at the surface
		default:
			b.vy = max(b.vy-30*dt, -18-float64(b.size)*4) // rising faster as they go, bigger ones faster
			b.y += b.vy * dt
			b.phase += dt * 5
		}
		if b.pop != 1 {
			live = append(live, b)
		}
	}
	return live
}

// drawSky draws the clouds.
func (f *fx) drawSky(screen *ebiten.Image) {
	for _, c := range f.clouds {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(c.x), math.Floor(c.y))
		screen.DrawImage(c.img, &op)
	}
}

// drawRays goes just in front of the back plants.
func (f *fx) drawRays(screen *ebiten.Image, secs float64) {
	for _, r := range f.rays {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(r.x+6*math.Sin(secs*r.hz+r.phase)), float64(f.skyH))
		op.ColorScale.ScaleAlpha(float32((0.3 + 0.15*math.Sin(secs*r.hz*3+r.phase)) * (1 - f.rayDim)))
		screen.DrawImage(r.img, &op)
	}
}

// drawWater draws the bubbles and specks.
// addWake leaves a fleck of stirred water at (x, y), drifting the way dir points.
func (f *fx) addWake(x, y, dir float64) {
	f.wakes = append(f.wakes, wake{x, y, dir * (1 + f.r.Float64()*2), 1})
}

func (f *fx) drawWater(screen *ebiten.Image) {
	for _, p := range f.smoke {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(p.x)-1, math.Floor(p.y)-1)
		op.ColorScale.ScaleAlpha(float32(0.5 * p.life))
		screen.DrawImage(f.puff, &op)
	}
	for _, w := range f.wakes {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(w.x), math.Floor(w.y))
		op.ColorScale.ScaleAlpha(float32(0.9 * w.life))
		screen.DrawImage(f.dot, &op)
	}
	for _, m := range f.motes {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(m.x), math.Floor(m.y))
		img := f.dot
		op.ColorScale.ScaleAlpha(0.45)
		if m.glow { // a twinkle of living light
			img = f.glowDot
			op.ColorScale.ScaleAlpha(float32(0.4 + 1.2*max(0, math.Sin(m.phase))))
		}
		screen.DrawImage(img, &op)
	}
	f.drawBubbles(screen, f.bubbles)
}

func (f *fx) drawBubbles(screen *ebiten.Image, bs []bubble) {
	for _, b := range bs {
		img := f.bubble[b.size-1]
		if b.pop > 0 {
			img = f.bubble[3]
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(b.x+b.amp*math.Sin(b.phase)), math.Floor(b.y))
		screen.DrawImage(img, &op)
	}
}

// drawChest draws what the treasure chest lets out, just in front of it.
func (f *fx) drawChest(screen *ebiten.Image) {
	for _, c := range f.coins {
		img := f.coin[0]
		if c.y < c.floor && int(c.spin)%2 == 1 {
			img = f.coin[1]
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(c.x), math.Floor(c.y))
		op.ColorScale.ScaleAlpha(float32(min(1, 2*c.life)))
		screen.DrawImage(img, &op)
	}
	f.drawBubbles(screen, f.gushes)
}

// surfaceRows is how tall the waterline band is: the crest moves up to 4 rows either way.
const surfaceRows = 9

// crest is the waterline's offset in rows at world x and time t: three slow
// waves of different lengths, and now and then a swell a pixel or two taller.
func crest(wx, t float64) int {
	v := 0.8*math.Sin(wx/13+t*0.45) + 0.45*math.Sin(wx/6.3-t*0.7+1.3) + 0.35*math.Sin(wx/31+t*0.25+2.1)
	if g := gust(wx/37 + t*0.12); math.Abs(g) > 0.6 {
		v += math.Copysign((math.Abs(g)-0.6)*5, g) // up to two rows, rarely
	}
	return int(math.Round(v))
}

// emerge marks where img, drawn at x0, y0, rises out of the water through the
// waterline band, so the band shows it dry above the crest, the crest running
// across it, and tinted below like everything else in the water.
func (f *fx) emerge(img *image.RGBA, x0, y0 int) {
	if f.skyH == 0 || f.frozen {
		return
	}
	if f.dry == nil {
		f.dry, f.wet = make([]color.RGBA, f.w*surfaceRows), make([]color.RGBA, f.w*surfaceRows)
	}
	top := f.skyH - surfaceRows/2
	for yy := range surfaceRows {
		for x := range img.Rect.Dx() {
			sx, y := x0+x, top+yy-y0
			if sx < 0 || sx >= f.w || y < 0 || y >= img.Rect.Dy() {
				continue
			}
			if c := img.RGBAAt(x, y); c.A == 255 {
				f.dry[yy*f.w+sx], f.wet[yy*f.w+sx] = c, blend(c, f.tintC, float64(f.tintA))
			}
		}
	}
}

// drawSurface redraws the waterline band for time t (already scaled by the
// Speed setting): sky above the crest, a bright crest, water below, and
// anything rising out of the water showing through all but the crest.
func (f *fx) drawSurface(screen *ebiten.Image, t float64) {
	if f.skyH == 0 || f.frozen {
		return // far below the surface, or under the ice
	}
	top := f.skyH - surfaceRows/2
	for x := range f.w {
		c := f.skyH + crest(float64(f.px+x), t)
		for yy := range surfaceRows {
			y := top + yy
			col, k := f.lo, yy*f.w+x
			switch {
			case y < c:
				col = f.water.RGBAAt(x, min(y, f.skyH-1))
				if f.dry != nil && f.dry[k].A != 0 {
					col = f.dry[k]
				}
			case y == c:
				col = f.hi
			case f.wet != nil && f.wet[k].A != 0:
				col = f.wet[k]
			}
			i := 4 * k
			f.surfacePix[i], f.surfacePix[i+1], f.surfacePix[i+2], f.surfacePix[i+3] = col.R, col.G, col.B, 255
		}
	}
	f.surface.WritePixels(f.surfacePix)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(0, float64(top))
	screen.DrawImage(f.surface, &op)
}
