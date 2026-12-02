package tank

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strconv"
	"testing"

	"github.com/HighSkai/bitquarium/internal/palette"
)

var paneSizes = []Pane{{W: 480, H: 270, World: 1404}, {W: 412, H: 258, X: 480, World: 1404}, {W: 512, H: 288, X: 892, World: 1404}, {W: 456, H: 256, World: 456}}

// The art lint: every random tank must be drawable without anything floating,
// clipped or off screen.
func TestArtLint(t *testing.T) {
	for seed := range uint64(150) {
		for _, p := range paneSizes {
			tk := Build(seed, seed%2 == 1, p, []float64{0.5, 1, 1.6}[seed%3])
			for _, it := range tk.Items {
				name := func() string { return it.Kind }
				if it.Clipped {
					t.Errorf("seed %d %dx%d: %s drew past its canvas", seed, p.W, p.H, name())
				}
				if it.X < 0 || it.X+it.Img.Rect.Dx() > p.W || it.Y+it.Img.Rect.Dy() > p.H {
					t.Errorf("seed %d %dx%d: %s at %d,%d size %v is off screen", seed, p.W, p.H, name(), it.X, it.Y, it.Img.Rect.Size())
				}
				if it.OnSand {
					if top := p.H - tk.SandTop(it.RootX); it.RootY < top || it.RootY >= p.H {
						t.Errorf("seed %d %dx%d: %s planted at row %d, outside the sand (%d..%d)", seed, p.W, p.H, name(), it.RootY, top, p.H)
					}
				}
			}
		}
	}
}

func TestSameSeedSameTank(t *testing.T) {
	a := Build(7, false, paneSizes[0], 1).Render()
	b := Build(7, false, paneSizes[0], 1).Render()
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("two builds of seed 7 differ")
	}
}

func TestWaterRunsLightToDeepInRampColors(t *testing.T) {
	r := palette.Mat(palette.ID("fresh water"))
	img := water(64, 270, r)
	allowed := map[color.RGBA]bool{r[palette.Light]: true, r[palette.Base]: true, r[palette.Shade]: true, r[palette.Deep]: true}
	for y := range 270 {
		for x := range 64 {
			if c := img.RGBAAt(x, y); !allowed[c] {
				t.Fatalf("pixel %d,%d is %v, not a water ramp color", x, y, c)
			}
		}
	}
	for x := range 64 {
		if img.RGBAAt(x, 0) != r[palette.Light] || img.RGBAAt(x, 269) != r[palette.Deep] {
			t.Fatalf("column %d doesn't run from light at the top to deep at the bottom", x)
		}
	}
}

// TestSheet writes a contact sheet of random tanks for art review:
//
//	BITQUARIUM_SHEET=sheet.png go test ./internal/tank -run Sheet
func TestSheet(t *testing.T) {
	out := os.Getenv("BITQUARIUM_SHEET")
	if out == "" {
		t.Skip("set BITQUARIUM_SHEET to write the sheet")
	}
	const cols, rows, w, h, gap = 3, 4, 480, 270, 4
	sheet := image.NewRGBA(image.Rect(0, 0, cols*(w+gap), rows*(h+gap)))
	for i := range cols * rows {
		reef := os.Getenv("BITQUARIUM_REEF") != ""
		tk := Build(uint64(100+i*2), reef, Pane{W: w, H: h, World: w}, 1)
		at := image.Pt(i%cols*(w+gap), i/cols*(h+gap))
		draw.Draw(sheet, image.Rectangle{at, at.Add(image.Pt(w, h))}, tk.Render(), image.Point{}, draw.Src)
	}
	writePNG(t, out, sheet)
}

// TestCloseUp writes one tank at 3× for pixel-level review:
//
//	BITQUARIUM_CLOSEUP=tank.png BITQUARIUM_SEED=104 go test ./internal/tank -run CloseUp
func TestCloseUp(t *testing.T) {
	out := os.Getenv("BITQUARIUM_CLOSEUP")
	if out == "" {
		t.Skip("set BITQUARIUM_CLOSEUP to write the close-up")
	}
	seed, _ := strconv.ParseUint(os.Getenv("BITQUARIUM_SEED"), 10, 64)
	img := Build(seed, os.Getenv("BITQUARIUM_REEF") != "", Pane{W: 480, H: 270, World: 480}, 1).Render()
	big := image.NewRGBA(image.Rect(0, 0, 480*3, 270*3))
	for y := range big.Rect.Dy() {
		for x := range big.Rect.Dx() {
			big.SetRGBA(x, y, img.RGBAAt(x/3, y/3))
		}
	}
	writePNG(t, out, big)
}

func writePNG(t *testing.T, path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
