// Package scene is one pane: the aquarium on one monitor, showing its slice of
// a tank that spans every monitor.
//
// Panes never talk to each other. Each builds the same tank from the shared
// seed and counts ticks from the shared start time, so a fish leaving one
// screen arrives on the next.
package scene

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/settings"
	"github.com/HighSkai/bitquarium/internal/tank"
	"github.com/HighSkai/bitquarium/internal/win"
)

const tps = 60 // simulation ticks per second

type Options struct {
	Monitor  int    // index into ebiten.AppendMonitors; 0 is the main screen
	Seed     uint64 // the tank
	Start    int64  // Unix nanoseconds every pane counts ticks from
	MainOnly bool   // the world is just this screen
}

type game struct {
	o       Options
	speed   float64
	density float64
	reef    bool
	title   string
	updates int

	ready    bool
	monitors []win.Rect // what the layout was built from
	mine     win.Rect
	pane     pane
	worldW   int
	bg       *ebiten.Image // water, sand, hardscape and plants
	marker   *ebiten.Image // shortcut: a test square standing in for fish until milestone 3
	tick     int64
	drawn    int64 // tick/2 of the last frame drawn
}

func Run(o Options) error {
	s, _, err := settings.Load(settings.Path())
	if err != nil {
		fmt.Fprintln(os.Stderr, "settings:", err)
	}
	g := &game{
		o:       o,
		speed:   s.SpeedFactor(),
		density: s.PlantDensity(),
		reef:    tank.Reef(s.Tank, o.Seed),
		title:   fmt.Sprintf("Bitquarium pane %d", os.Getpid()), // unique, so the pane can find its own window
	}
	if ms := ebiten.AppendMonitors(nil); o.Monitor < len(ms) {
		ebiten.SetMonitor(ms[o.Monitor])
	}
	ebiten.SetWindowTitle(g.title)
	ebiten.SetFullscreen(true)
	ebiten.SetWindowFloating(true) // always on top: Windows won't bring a window started in the background to the front
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	ebiten.SetScreenClearedEveryFrame(false) // lets Draw skip frames and keep the last one on screen
	// Single thread, so Update runs on the window's thread, where AllowDisplaySleep has to be called.
	return ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{SingleThread: true})
}

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination // the tray's global Esc usually gets there first
	}
	if g.updates++; g.updates%tps == 1 { // once a second
		win.AllowDisplaySleep()
		g.place()
	}
	g.tick = (time.Now().UnixNano() - g.o.Start) * tps / int64(time.Second)
	return nil
}

// place finds the monitor this pane landed on and its slice of the world,
// rebuilding when the monitor setup changes.
func (g *game) place() {
	mine, ok := win.WindowMonitor(g.title)
	if !ok {
		return
	}
	all := win.Monitors()
	if g.o.MainOnly {
		all = []win.Rect{mine}
	}
	if g.ready && mine == g.mine && slices.Equal(all, g.monitors) {
		return
	}
	g.mine, g.monitors = mine, all
	g.pane, g.worldW = layout(all, mine)
	t := tank.Build(g.o.Seed, g.reef, tank.Pane{W: g.pane.w, H: g.pane.h, X: g.pane.x}, g.density)
	g.bg = ebiten.NewImageFromImage(t.Render()) // one image while nothing in the scenery moves
	if g.marker == nil {
		g.marker = ebiten.NewImage(12, 6)
		g.marker.Fill(palette.Mat(palette.ID("orange"))[palette.Base])
	}
	g.ready = true
}

func (g *game) Draw(screen *ebiten.Image) {
	if !g.ready {
		water := palette.ID("fresh water")
		if g.reef {
			water = palette.ID("reef water")
		}
		screen.Fill(palette.Mat(water)[palette.Deep])
		return
	}
	if g.tick/2 == g.drawn {
		return // 30 fps is plenty for slow fish, and halves the work
	}
	g.drawn = g.tick / 2
	screen.DrawImage(g.bg, nil)

	// The marker crosses the whole world at 40 canvas px/s and starts over.
	// Its position comes only from the tick, so every pane agrees on it.
	w := g.marker.Bounds().Dx()
	x := int(float64(g.tick)*g.speed*40/tps)%(g.worldW+w) - w - g.pane.x
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(g.pane.h/2))
	screen.DrawImage(g.marker, &op)
}

func (g *game) Layout(w, h int) (int, int) {
	if !g.ready {
		return w, h
	}
	return g.pane.w, g.pane.h
}

// DrawFinalScreen scales the canvas by a whole number so every pixel is the
// same size; Ebitengine's default would stretch it to fit exactly.
func (g *game) DrawFinalScreen(screen ebiten.FinalScreen, off *ebiten.Image, geoM ebiten.GeoM) {
	var op ebiten.DrawImageOptions // the zero filter is nearest-neighbor
	if g.ready {
		op.GeoM.Scale(float64(g.pane.scale), float64(g.pane.scale))
	} else {
		op.GeoM = geoM
	}
	screen.DrawImage(off, &op)
}
