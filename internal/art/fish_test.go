package art

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/HighSkai/bitquarium/internal/palette"
)

func TestFishFramesStayCentered(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 40 {
		for _, s := range allSpecies() {
			frames := NewGenome(r, s).Frames()
			if len(frames) != 10 {
				t.Fatalf("%s: %d frames, want 10", s.Name, len(frames))
			}
			for i, f := range frames {
				if f.C.Clipped {
					t.Errorf("%s frame %d drew past its canvas", s.Name, i)
				}
				if f.RootX < 0 || f.RootX >= f.C.W || f.RootY < 0 || f.RootY >= f.C.H {
					t.Errorf("%s frame %d: root %d,%d outside its %dx%d sprite", s.Name, i, f.RootX, f.RootY, f.C.W, f.C.H)
				}
			}
		}
	}
}

func TestCrabFramesMatch(t *testing.T) {
	f := Crab()
	if f[0].C.W != f[1].C.W || f[0].C.H != f[1].C.H || f[0].C.Clipped || f[1].C.Clipped {
		t.Fatal("the crab's two frames differ in size or drew past their canvas")
	}
}

// TestFishSheet writes every species, three looks each, both ways and turning, at 4×:
//
//	BITQUARIUM_FISH=fish.png go test ./internal/art -run FishSheet
//
// BITQUARIUM_CAST=kelp (or any theme) draws just that theme's fish.
func TestFishSheet(t *testing.T) {
	out := os.Getenv("BITQUARIUM_FISH")
	if out == "" {
		t.Skip("set BITQUARIUM_FISH to write the sheet")
	}
	const cell, scale = 44, 4
	species := allSpecies()
	if os.Getenv("BITQUARIUM_DEEP") != "" {
		species = append(Twilight, Deep...)
	}
	if c := os.Getenv("BITQUARIUM_CAST"); c != "" { // just one theme's fish
		species = Casts[c]
	}
	sheet := image.NewRGBA(image.Rect(0, 0, 3*3*cell*scale, len(species)*cell*scale))
	draw.Draw(sheet, sheet.Rect, &image.Uniform{color.RGBA{47, 127, 122, 255}}, image.Point{}, draw.Src)
	r := rand.New(rand.NewPCG(9, 9))
	for row, s := range species {
		for look := range 3 {
			frames := NewGenome(r, s).Frames()
			for k, f := range []Sprite{frames[0], frames[6], frames[8]} {
				img := f.Image(color.RGBA{}, 0)
				ox, oy := (look*3+k)*cell+cell/2-f.RootX, row*cell+cell/2-f.RootY
				for y := range img.Rect.Dy() {
					for x := range img.Rect.Dx() {
						if c := img.RGBAAt(x, y); c.A != 0 {
							draw.Draw(sheet, image.Rect((ox+x)*scale, (oy+y)*scale, (ox+x+1)*scale, (oy+y+1)*scale), &image.Uniform{c}, image.Point{}, draw.Over)
						}
					}
				}
			}
		}
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, sheet)
}

// allSpecies is every cast's fish, each once.
func allSpecies() []*Species {
	seen := map[*Species]bool{}
	var out []*Species
	for _, theme := range []string{"fresh", "blackwater", "reef", "kelp", "wreck", "ice", "twilight", "deep"} {
		for _, s := range Cast(theme) {
			if !seen[s] {
				seen[s], out = true, append(out, s)
			}
		}
	}
	return out
}

// Every cast can stock a tank: a centerpiece, a school and a rare fish.
func TestCastsCanStockATank(t *testing.T) {
	for theme, cast := range Casts {
		var star, school, rare bool
		for _, s := range cast {
			star, school, rare = star || s.Star, school || s.School, rare || s.Rare
		}
		if !star || !school || !rare {
			t.Errorf("%s cast: star %v, school %v, rare %v; it needs all three", theme, star, school, rare)
		}
	}
}

func TestChestFramesMatch(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 5))
	for range 20 {
		f := Chest(r, between(r, 1.5, 2.6), palette.ID("sand"))
		if f[0].C.W != f[1].C.W || f[0].C.H != f[1].C.H || f[0].RootX != f[1].RootX || f[0].RootY != f[1].RootY || f[0].C.Clipped || f[1].C.Clipped {
			t.Fatal("the chest's two frames differ in size or root, or drew past their canvas")
		}
	}
}
