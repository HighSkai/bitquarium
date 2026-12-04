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
			tk := Build(seed, Themes[seed%uint64(len(Themes))], p, []float64{0.5, 1, 1.6}[seed%3])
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
	a := Build(7, "fresh", paneSizes[0], 1).Render()
	b := Build(7, "fresh", paneSizes[0], 1).Render()
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("two builds of seed 7 differ")
	}
}

func TestWaterRunsLightToDeepBelowTheSky(t *testing.T) {
	r := palette.Mat(palette.ID("fresh water"))
	const skyH = 20
	img := water(64, 270, skyH, r)
	allowed := map[color.RGBA]bool{}
	for _, c := range []color.RGBA{r[palette.Light], r[palette.Base], r[palette.Shade], r[palette.Deep]} {
		allowed[c] = true
	}
	for _, p := range [][2]uint8{{palette.Light, palette.Base}, {palette.Base, palette.Shade}, {palette.Shade, palette.Deep}} {
		allowed[mix(r[p[0]], r[p[1]])] = true
	}
	for y := skyH; y < 270; y++ {
		for x := range 64 {
			if c := img.RGBAAt(x, y); !allowed[c] {
				t.Fatalf("pixel %d,%d is %v, not a water color", x, y, c)
			}
		}
	}
	for x := range 64 {
		if img.RGBAAt(x, skyH) != r[palette.Light] || img.RGBAAt(x, 269) != r[palette.Deep] {
			t.Fatalf("column %d doesn't run from light at the waterline to deep at the bottom", x)
		}
		if allowed[img.RGBAAt(x, skyH-1)] {
			t.Fatalf("column %d has water above the waterline", x)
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
		tk := Build(uint64(100+i*2), theme(), Pane{W: w, H: h, World: w}, 1)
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
	img := Build(seed, theme(), Pane{W: 480, H: 270, World: 480}, 1).Render()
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

// theme is BITQUARIUM_THEME for the review images, freshwater by default.
func theme() string {
	if t := os.Getenv("BITQUARIUM_THEME"); t != "" {
		return t
	}
	return "fresh"
}

func TestChestIsRareAndNeverDeep(t *testing.T) {
	count := map[string]int{}
	for seed := range uint64(2000) {
		for _, th := range []string{"fresh", "wreck", "deep"} {
			if x, ok := ChestX(seed, 1404, th); ok {
				count[th]++
				if x < 0 || x >= 1404 {
					t.Fatalf("seed %d: chest at %d, outside the world", seed, x)
				}
			}
		}
	}
	if count["deep"] != 0 || count["fresh"] < 300 || count["fresh"] > 500 || count["wreck"] < 900 || count["wreck"] > 1100 {
		t.Fatalf("chests in 2000 tanks: %v; want about 400 fresh, 1000 wrecks, no deep", count)
	}
	for seed := range uint64(2000) {
		if _, ok := ChestX(seed, 480, "reef"); ok {
			if tk := Build(seed, "reef", Pane{W: 480, H: 270, World: 480}, 1); tk.Chest == nil {
				t.Fatalf("seed %d: the chest's tank has no chest", seed)
			}
			return
		}
	}
}
