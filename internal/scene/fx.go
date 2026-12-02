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

// fx is this screen's atmosphere: bubbles, drifting specks, light rays and
// the rippling surface. It is local to the pane; nothing here crosses bezels.
type fx struct {
	r          *rand.Rand
	w, h       int
	speed      float64
	stone      *[2]int
	stoneRate  float64 // air-stone bubbles per second
	pearls     [][2]int
	pearlEvery float64 // seconds between pearls from one spot, on average
	carry      float64 // fractional bubbles owed by the air stone

	bubbles []bubble
	motes   []mote
	rays    []ray
	surface [4]*ebiten.Image
	bubble  [4]*ebiten.Image // radius 1, 2, 3 and a popping ring
	dot     *ebiten.Image
	speck   color.RGBA
}

type bubble struct {
	x, y, vy, phase, amp float64
	size, pop            int // pop counts down the frames of the burst
}

type mote struct{ x, y, vx, vy float64 }

type ray struct {
	img          *ebiten.Image
	x, phase, hz float64
}

func newFX(seed uint64, t *tank.Tank, bubbles string, speed float64) *fx {
	r := rand.New(rand.NewPCG(seed, 0xB0BB1E^uint64(int64(t.X))))
	water := palette.Mat(palette.ID("fresh water"))
	if t.Reef {
		water = palette.Mat(palette.ID("reef water"))
	}
	f := &fx{r: r, w: t.W, h: t.H, speed: speed, stone: t.Stone, speck: water[palette.Highlight]}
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

	// drifting specks, about one per 3,000 pixels of water
	for range t.W * t.H / 3000 {
		f.motes = append(f.motes, mote{r.Float64() * float64(t.W), r.Float64() * float64(t.H), (r.Float64() - 0.5) * 2, r.Float64()*1.5 - 0.5})
	}

	// light rays: slanted, dithered beams that fade toward the sand
	for range 3 + r.IntN(4) {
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

	// the surface: a band of light with a ripple running along it, four frames
	for i := range f.surface {
		img := image.NewRGBA(image.Rect(0, 0, t.W, 5))
		for x := range t.W {
			y := int(math.Round(2 + 1.4*math.Sin(float64(x)/7+float64(i)*math.Pi/2) + 0.6*math.Sin(float64(t.X+x)/23)))
			for yy := 0; yy < y; yy++ {
				img.SetRGBA(x, yy, lo)
			}
			img.SetRGBA(x, y, hi)
		}
		f.surface[i] = ebiten.NewImageFromImage(img)
	}
	return f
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
func (f *fx) emit(x, y float64, size int) {
	f.bubbles = append(f.bubbles, bubble{x: x, y: y, vy: -4 - f.r.Float64()*4, phase: f.r.Float64() * 6, amp: 0.4 + f.r.Float64()*0.8, size: size})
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
	live := f.bubbles[:0]
	for _, b := range f.bubbles {
		switch {
		case b.pop > 0:
			b.pop--
		case b.y <= 3:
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
	f.bubbles = live
	for i := range f.motes {
		m := &f.motes[i]
		m.vx += (f.r.Float64() - 0.5) * 0.3
		m.vx = max(-2, min(2, m.vx))
		m.x = math.Mod(m.x+m.vx*dt+float64(f.w), float64(f.w))
		m.y = math.Mod(m.y+m.vy*dt+float64(f.h), float64(f.h))
	}
}

// drawRays goes just in front of the back plants.
func (f *fx) drawRays(screen *ebiten.Image, secs float64) {
	for _, r := range f.rays {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(r.x+6*math.Sin(secs*r.hz+r.phase)), 0)
		op.ColorScale.ScaleAlpha(float32(0.3 + 0.15*math.Sin(secs*r.hz*3+r.phase)))
		screen.DrawImage(r.img, &op)
	}
}

// drawWater draws the bubbles and specks.
func (f *fx) drawWater(screen *ebiten.Image) {
	for _, m := range f.motes {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(m.x), math.Floor(m.y))
		op.ColorScale.ScaleAlpha(0.45)
		screen.DrawImage(f.dot, &op)
	}
	for _, b := range f.bubbles {
		img := f.bubble[b.size-1]
		if b.pop > 0 {
			img = f.bubble[3]
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(b.x+b.amp*math.Sin(b.phase)), math.Floor(b.y))
		screen.DrawImage(img, &op)
	}
}

func (f *fx) drawSurface(screen *ebiten.Image, secs float64) {
	screen.DrawImage(f.surface[int(secs*2.5*f.speed)%4], nil)
}
