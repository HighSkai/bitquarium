package art

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand/v2"
	"os"
	"testing"
)

func TestFishFramesStayCentered(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 40 {
		for _, s := range append(append(append(Freshwater, Reef...), Twilight...), Deep...) {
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
func TestFishSheet(t *testing.T) {
	out := os.Getenv("BITQUARIUM_FISH")
	if out == "" {
		t.Skip("set BITQUARIUM_FISH to write the sheet")
	}
	const cell, scale = 44, 4
	species := append(append(append(Freshwater, Reef...), Twilight...), Deep...)
	if os.Getenv("BITQUARIUM_DEEP") != "" {
		species = append(Twilight, Deep...)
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
