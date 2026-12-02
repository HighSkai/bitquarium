// Package scene is one pane: the aquarium on one monitor, showing its slice of
// a tank that spans every monitor.
//
// Panes never talk to each other. Each builds the same fish from the shared
// seed and steps them to the tick the shared start time says it is, so a fish
// leaving one screen arrives on the next.
package scene

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/HighSkai/bitquarium/internal/palette"
	"github.com/HighSkai/bitquarium/internal/settings"
	"github.com/HighSkai/bitquarium/internal/sim"
	"github.com/HighSkai/bitquarium/internal/tank"
	"github.com/HighSkai/bitquarium/internal/win"
)

// ErrResync means the pane fell far behind its clock (the PC slept). The
// tray restarts every pane on the same tank rather than replaying the gap.
var ErrResync = errors.New("scene: fell behind the shared clock")

type Options struct {
	Monitor  int    // index into ebiten.AppendMonitors; 0 is the main screen
	Seed     uint64 // the tank
	Start    int64  // Unix nanoseconds every pane counts ticks from
	MainOnly bool   // the world is just this screen
}

type game struct {
	o         Options
	s         settings.Settings
	reef      bool
	title     string
	updates   int
	caughtUp  bool // the world has reached the clock once; after that, a big gap means sleep
	drawnTick int64

	ready    bool
	monitors []win.Rect // what the layout was built from
	mine     win.Rect
	pane     pane
	tank     *tank.Tank
	layers   [3]*ebiten.Image // back (with the water), middle, front
	world    *sim.World
	fish     [][]sprite // per group: the genome's frames
}

type sprite struct {
	img          *ebiten.Image
	rootX, rootY int
}

func Run(o Options) error {
	s, _, err := settings.Load(settings.Path())
	if err != nil {
		fmt.Fprintln(os.Stderr, "settings:", err)
	}
	g := &game{
		o:     o,
		s:     s,
		reef:  tank.Reef(s.Tank, o.Seed),
		title: fmt.Sprintf("Bitquarium pane %d", os.Getpid()), // unique, so the pane can find its own window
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
	if g.updates++; g.updates%sim.TPS == 1 { // once a second
		win.AllowDisplaySleep()
		g.place()
	}
	if g.world == nil {
		return nil
	}
	target := g.clock()
	if g.caughtUp && target-g.world.Tick > 5*sim.TPS {
		return ErrResync
	}
	for steps := 0; g.world.Tick < target && steps < 4*sim.TPS; steps++ { // a big catch-up is spread over a few frames
		g.world.Step()
	}
	g.caughtUp = g.caughtUp || g.world.Tick >= target
	return nil
}

// clock is the tick every pane should be on now.
func (g *game) clock() int64 {
	return (time.Now().UnixNano() - g.o.Start) * sim.TPS / int64(time.Second)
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
	var worldW int
	g.pane, worldW = layout(all, mine)
	g.tank = tank.Build(g.o.Seed, g.reef, tank.Pane{W: g.pane.w, H: g.pane.h, X: g.pane.x}, g.s.PlantDensity())
	for i, l := range g.tank.Layers() {
		g.layers[i] = ebiten.NewImageFromImage(l)
	}

	g.world = sim.New(g.o.Seed, float64(worldW), len(all), sim.PerScreen(g.s.Fish), g.s.SpeedFactor())
	g.caughtUp = false
	fog := g.tank.Fog()
	g.fish = g.fish[:0]
	for _, grp := range g.world.Groups {
		var frames []sprite
		for _, f := range grp.Genome.Frames() {
			amount := 0.0
			if grp.Layer == 0 {
				amount = 0.3 // fish behind the back plants fade like the plants do
			}
			frames = append(frames, sprite{ebiten.NewImageFromImage(f.Image(fog, amount)), f.RootX, f.RootY})
		}
		g.fish = append(g.fish, frames)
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
	if g.world.Tick/2 == g.drawnTick {
		return // 30 fps is plenty for slow fish, and halves the work
	}
	g.drawnTick = g.world.Tick / 2
	for l, layer := range g.layers {
		screen.DrawImage(layer, nil)
		g.drawFish(screen, l)
	}
}

// drawFish draws the fish swimming in layer l that are on this screen.
func (g *game) drawFish(screen *ebiten.Image, l int) {
	for gi, grp := range g.world.Groups {
		if grp.Layer != l {
			continue
		}
		halfH := grp.Genome.H / 2
		for _, f := range g.world.Fish[grp.First : grp.First+grp.Size] {
			x := f.X - float64(g.pane.x)
			if x < -40 || x > float64(g.pane.w)+40 {
				continue
			}
			frame := int(f.Phase*4) % 4
			switch {
			case f.Turning > 0 && f.Facing > 0:
				frame = 8
			case f.Turning > 0:
				frame = 9
			case f.Facing < 0:
				frame += 4
			}
			// depth 0 is just under the surface, 1 is resting on the sand at this layer's depth
			floor := float64(g.tank.Ground(min(max(int(x), 0), g.pane.w-1), tank.LayerZ[l]))
			top := 3 + halfH
			y := top + f.D*(floor-halfH-top)
			s := g.fish[gi][frame]
			var op ebiten.DrawImageOptions
			op.GeoM.Translate(math.Floor(x)-float64(s.rootX), math.Floor(y)-float64(s.rootY))
			screen.DrawImage(s.img, &op)
		}
	}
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
