package scene

import (
	"image/color"
	"image/png"
	"os"
	"testing"

	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/win"
)

func rect(x, y, w, h int32) win.Rect { return win.Rect{Left: x, Top: y, Right: x + w, Bottom: y + h} }

func TestPaneSize(t *testing.T) {
	for _, c := range []struct {
		w, h int32
		want pane
	}{
		{1920, 1080, pane{w: 480, h: 270, scale: 4}},
		{2560, 1440, pane{w: 512, h: 288, scale: 5}},
		{3840, 2160, pane{w: 480, h: 270, scale: 8}},
		{2880, 1800, pane{w: 412, h: 258, scale: 7}},
		{1366, 768, pane{w: 456, h: 256, scale: 3}},
		{320, 100, pane{w: 320, h: 100, scale: 1}},
	} {
		if got := paneSize(rect(0, 0, c.w, c.h)); got != c.want {
			t.Errorf("%dx%d: got %+v, want %+v", c.w, c.h, got, c.want)
		}
	}
}

func TestLayoutLinesMonitorsUpLeftToRight(t *testing.T) {
	// A 1440p screen left of the main 1080p one, and a 4K screen to the right, listed out of order.
	left, main, right := rect(-2560, -200, 2560, 1440), rect(0, 0, 1920, 1080), rect(1920, 0, 3840, 2160)
	all := []win.Rect{main, right, left}
	for _, c := range []struct {
		mine  win.Rect
		wantX int
	}{{left, 0}, {main, 512}, {right, 512 + 480}} {
		p, world := layout(all, c.mine)
		if p.x != c.wantX || world != 512+480+480 {
			t.Errorf("monitor at %d: x=%d world=%d, want x=%d world=%d", c.mine.Left, p.x, world, c.wantX, 512+480+480)
		}
	}
}

func TestLayoutUnknownMonitorStandsAlone(t *testing.T) {
	p, world := layout([]win.Rect{rect(0, 0, 1920, 1080)}, rect(5000, 0, 1920, 1080))
	if p.x != 0 || world != 480 {
		t.Errorf("got x=%d world=%d, want a world of just this screen", p.x, world)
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
	if out := os.Getenv("BITQUARIUM_WATER"); out != "" { // write a copy to look at
		f, _ := os.Create(out)
		png.Encode(f, img)
		f.Close()
	}
}
