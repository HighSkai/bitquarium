package scene

// Feeding: a click drops a pinch of food where it lands, and the fish dash
// for it. Every pane has to drop it at the same tick or their fish would part
// ways, so a click is written to a small file that all of this aquarium's
// panes read, for a tick a moment ahead, and each pane feeds its world when
// it gets there. A pane that rebuilds its world replays every feeding.

import (
	"bytes"
	"cmp"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/sim"
	"github.com/HighSkai/bitquarium/internal/tank"
)

type feeding struct {
	tick int64
	x, d float64 // world x, and depth as sim.Flake measures it
}

// feedLead is how many ticks after a click its food appears: time enough
// for every pane to hear of it.
const feedLead = 9

func feedPath(start int64) string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("bitquarium-feed-%d.txt", start))
}

// click drops food at pane pixel x, y on every pane. Above the water it
// lands on the surface.
func (g *game) click(x, y int) {
	top := float64(g.tank.SkyH + 4)
	floor := float64(g.tank.Ground(min(max(x, 0), g.pane.w-1), tank.LayerZ[1]))
	d := min(1, max(0, (float64(y)-top)/(floor-top)))
	line := fmt.Sprintf("%d %.2f %.4f\n", g.clock()+feedLead, float64(g.pane.x+x), d)
	f, err := os.OpenFile(feedPath(g.o.Start), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = f.WriteString(line)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "feed:", err)
	}
}

// hear picks up the feedings any pane has written since it last looked.
func (g *game) hear() {
	path := feedPath(g.o.Start)
	st, err := os.Stat(path)
	if err != nil || st.Size() <= g.heard {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	buf := make([]byte, st.Size()-g.heard)
	n, _ := f.ReadAt(buf, g.heard)
	end := bytes.LastIndexByte(buf[:n], '\n') // whole lines only; the rest next time
	if end < 0 {
		return
	}
	g.heard += int64(end + 1)
	for _, line := range strings.Split(string(buf[:end]), "\n") {
		var fd feeding
		if _, err := fmt.Sscanf(line, "%d %g %g", &fd.tick, &fd.x, &fd.d); err != nil {
			continue
		}
		at, _ := slices.BinarySearchFunc(g.feedings, fd.tick+1, func(e feeding, t int64) int { return cmp.Compare(e.tick, t) })
		if at < g.fed { // heard too late to feed on time: feed now
			at = g.fed
			g.world.Feed(fd.x, fd.d)
			g.fed++
		}
		g.feedings = slices.Insert(g.feedings, at, fd)
	}
}

// feedDue feeds the world everything due by its current tick.
func (g *game) feedDue() {
	for g.fed < len(g.feedings) && g.feedings[g.fed].tick <= g.world.Tick {
		g.world.Feed(g.feedings[g.fed].x, g.feedings[g.fed].d)
		g.fed++
	}
}

// pointer shows the mouse while it moves, so you can see where food will
// land, and hides it again once it has been still for a few seconds.
func (g *game) pointer() {
	x, y := ebiten.CursorPosition()
	switch {
	case !g.pointed:
		g.pointed = true // where it was when the pane opened
	case x != g.cursor[0] || y != g.cursor[1]:
		if !g.showing {
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
			g.showing = true
		}
		g.still = 0
	case g.showing:
		if g.still++; g.still > 3*sim.TPS {
			ebiten.SetCursorMode(ebiten.CursorModeHidden)
			g.showing = false
		}
	}
	g.cursor = [2]int{x, y}
}

// flakeImages are the four kinds of flake: orange and red flakes, yellow and
// green crumbs.
func flakeImages() [4]*ebiten.Image {
	var out [4]*ebiten.Image
	for i, k := range []struct {
		mat string
		w   int
	}{{"sunset orange", 2}, {"red", 2}, {"yellow", 1}, {"fresh green", 1}} {
		r := palette.Mat(palette.ID(k.mat))
		img := image.NewRGBA(image.Rect(0, 0, k.w, 1))
		img.SetRGBA(0, 0, r[palette.Light])
		if k.w > 1 {
			img.SetRGBA(1, 0, r[palette.Shade])
		}
		out[i] = ebiten.NewImageFromImage(img)
	}
	return out
}

// drawFood draws the flakes on this screen, rocking a little as they sink.
func (g *game) drawFood(screen *ebiten.Image, secs float64) {
	top := float64(g.tank.SkyH + 4)
	for _, fl := range g.world.Food {
		x := fl.X - float64(g.pane.x)
		if x < -2 || x > float64(g.pane.w)+2 {
			continue
		}
		if fl.D < 1 {
			x += math.Sin(secs*1.6 + fl.X)
		}
		floor := float64(g.tank.Ground(min(max(int(x), 0), g.pane.w-1), tank.LayerZ[1]))
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(math.Floor(x), math.Floor(top+fl.D*(floor-top)))
		screen.DrawImage(g.flakes[fl.Kind], &op)
	}
}

// sweepFeeds deletes the feeding files of aquariums closed a day or more ago.
func sweepFeeds() {
	old, _ := filepath.Glob(filepath.Join(os.TempDir(), "bitquarium-feed-*.txt"))
	for _, p := range old {
		if st, err := os.Stat(p); err == nil && time.Since(st.ModTime()) > 24*time.Hour {
			os.Remove(p)
		}
	}
}
