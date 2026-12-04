// Package scene is one pane: the aquarium on one monitor, showing its slice of
// a tank that spans every monitor.
//
// Each pane builds the same fish from the shared seed and steps them to the
// tick the shared start time says it is, so a fish leaving one screen arrives
// on the next. The only thing panes share is a small file of feedings (see
// feed.go), so food dropped on one screen falls on every pane's fish alike.
package scene

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"runtime/debug"
	"slices"
	"sync/atomic"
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
	theme     string
	title     string
	updates   int
	beat      atomic.Int64 // when the loop last ran, in Unix ns, for watch
	frames    atomic.Int64 // frames actually drawn, for watch
	caughtUp  bool         // the world has reached the clock once; after that, a big gap means sleep
	drawnTick int64

	ready    bool
	monitors []win.Rect // what the layout was built from
	mine     win.Rect
	pane     pane
	tank     *tank.Tank
	bg       *ebiten.Image // sky, water and sand
	items    []scenery     // plants, rocks and corals, back to front
	world    *sim.World
	fish     [][]sprite // per group: the genome's frames
	fx       *fx
	jellies  []*jelly
	crab     *crab // the rare crab, if it lives on this screen
	lidUp    bool  // the treasure chest's lid was up last update

	feedings []feeding // every feeding this aquarium has had, in tick order
	fed      int       // how many of them this world has had
	heard    int64     // how far into the feeding file this pane has read
	flakes   [4]*ebiten.Image
	cursor   [2]int // where the mouse was last update
	pointed  bool   // cursor holds a real position
	showing  bool   // the mouse is visible
	still    int    // updates since it last moved
}

type sprite struct {
	img          *ebiten.Image
	rootX, rootY int
}

// scenery is one plant, rock or coral, ready to draw.
type scenery struct {
	still     *ebiten.Image
	poses     []*ebiten.Image // leaning left to right, for plants that sway
	open      *ebiten.Image   // the treasure chest with its lid up
	x, y      float64
	poseX     float64 // poses are this much wider on each side
	z         float64
	wx, phase float64 // its root in the world, and its own offset in the current
}

func (s scenery) draw(screen *ebiten.Image, t float64) {
	img, x := s.still, s.x
	if s.open != nil && lidOpen(t) {
		img = s.open
	}
	if s.poses != nil {
		c := current(t, s.wx, s.phase)
		img = s.poses[int(math.Round((c+1)/2*float64(len(s.poses)-1)))]
		x -= s.poseX
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(x, s.y)
	screen.DrawImage(img, &op)
}

// lidOpen reports whether the treasure chest's lid is up at time t: for four
// seconds in every twenty.
func lidOpen(t float64) bool { return math.Mod(t, 20) > 16 }

// current is the water's sideways push at world x and time t, in [-1, 1]:
// two slow waves rolling across the tank and a gust that comes and goes, so
// neighboring plants move alike but never in step.
func current(t, wx, phase float64) float64 {
	v := 0.45*math.Sin(t*0.7-wx/85+phase) + 0.25*math.Sin(t*1.7+wx/37+2.3*phase) + 0.45*gust(t*0.25+phase*3)
	return max(-1, min(1, v))
}

// gust is smooth 1-D value noise in [-1, 1].
func gust(x float64) float64 {
	i := math.Floor(x)
	f := x - i
	f = f * f * (3 - 2*f)
	h := func(i float64) float64 {
		u := uint64(int64(i)) * 0x9E3779B97F4A7C15
		u = (u ^ u>>29) * 0xBF58476D1CE4E5B9
		u ^= u >> 32
		return float64(u>>11)/float64(1<<53)*2 - 1
	}
	return h(i) + (h(i+1)-h(i))*f
}

func Run(o Options) error {
	s, _, err := settings.Load(settings.Path())
	if err != nil {
		fmt.Fprintln(os.Stderr, "settings:", err)
	}
	g := &game{
		o:     o,
		s:     s,
		theme: tank.Theme(s.Tank, o.Seed),
		title: fmt.Sprintf("Bitquarium pane %d", os.Getpid()), // unique, so the pane can find its own window
	}
	if ms := ebiten.AppendMonitors(nil); o.Monitor < len(ms) {
		ebiten.SetMonitor(ms[o.Monitor])
	}
	ebiten.SetWindowTitle(g.title)
	ebiten.SetFullscreen(true)
	ebiten.SetWindowFloating(true) // always on top: Windows won't bring a window started in the background to the front
	ebiten.SetInitFocused(false)   // never take focus, which could hang a fullscreen window as it opens; the tray's global Esc hotkey closes it
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	ebiten.SetScreenClearedEveryFrame(false) // lets Draw skip frames and keep the last one on screen
	g.beat.Store(time.Now().UnixNano())
	go g.watch()
	if o.Monitor == 0 {
		go sweepFeeds()
	}
	// Single thread, so Update runs on the window's thread, where AllowDisplaySleep has to be called.
	// A transparent screen has Windows compose the aquarium like any other window
	// (and Ebitengine draw it with OpenGL), instead of flipping a full-screen
	// DirectX swap chain straight to the display: on an AMD laptop that flip path
	// crashed the PC, and is the likely cause of panes freezing as they open.
	// Everything drawn is opaque, so nothing behind shows through.
	return ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{SingleThread: true, ScreenTransparent: true})
}

func (g *game) Update() error {
	g.beat.Store(time.Now().UnixNano())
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
		return fmt.Errorf("%w by %.1f s", ErrResync, float64(target-g.world.Tick)/sim.TPS)
	}
	g.pointer()
	if x, y := ebiten.CursorPosition(); inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && x >= 0 && y >= 0 && x < g.pane.w && y < g.pane.h {
		g.click(x, y)
	}
	if g.updates%2 == 0 {
		g.hear()
	}
	for steps := 0; g.world.Tick < target && steps < 4*sim.TPS; steps++ { // a big catch-up is spread over a few frames
		g.feedDue()
		g.world.Step()
	}
	g.caughtUp = g.caughtUp || g.world.Tick >= target
	g.fx.update()
	if c := g.tank.Chest; c != nil {
		up := lidOpen(float64(g.world.Tick) / sim.TPS * g.s.SpeedFactor())
		if up && !g.lidUp {
			g.fx.spill(c, g.bubbles())
		}
		g.lidUp = up
	}
	if g.crab != nil {
		g.crab.update(g.s.SpeedFactor() / sim.TPS)
	}
	for _, j := range g.jellies {
		j.update(g.s.SpeedFactor() / sim.TPS)
	}
	// Fish on this screen breathe out the odd bubble and leave a faint wake when they swim briskly.
	for _, grp := range g.world.Groups {
		cruise := grp.Genome.Speed * g.s.SpeedFactor()
		for _, f := range g.world.Fish[grp.First : grp.First+grp.Size] {
			x := f.X - float64(g.pane.x)
			if x < 0 || x >= float64(g.pane.w) {
				continue
			}
			y := g.fishY(x, f.D, grp)
			if g.bubbles() && g.fx.r.IntN(sim.TPS*14) == 0 {
				g.fx.emit(x+f.Facing*grp.Genome.L/2, y-1, 1)
			}
			if math.Abs(f.VX) > cruise*0.5 && f.D < 0.97 {
				tail := x - f.Facing*grp.Genome.L*0.6
				if g.fx.r.IntN(5) == 0 {
					g.fx.addWake(tail, y+g.fx.r.Float64()*3-1.5, -f.Facing)
				}
				if g.bubbles() && g.fx.r.IntN(sim.TPS*3) == 0 { // a tiny bubble shed from the tail
					g.fx.emit(tail, y, 1)
				}
			}
		}
	}
	return nil
}

// bubbles reports whether fish breathe out bubbles: the setting allows it
// and the tank isn't so deep that bubbles would look out of place.
func (g *game) bubbles() bool { return g.s.Bubbles != "off" && !tank.Deep(g.theme) }

// watch ends the pane if, in its first half minute, its loop stalls or it
// stops drawing new frames, as fresh windows have now and then frozen for
// good. Exiting as for ErrResync has the tray reopen the same tank. It
// terminates rather than exits, since a stuck graphics call could hang the
// usual shutdown too. It also logs how the first 10 s went, so a freeze that
// slips past it (the loop and drawing fine, the display not) shows as such.
func (g *game) watch() {
	last, changed := int64(-1), time.Now()
	for i := 1; i <= 30; i++ {
		time.Sleep(time.Second)
		f := g.frames.Load()
		if f != last {
			last, changed = f, time.Now()
		}
		idle := time.Since(time.Unix(0, g.beat.Load()))
		if idle > 6*time.Second || time.Since(changed) > 6*time.Second {
			fmt.Fprintf(os.Stderr, "pane %d froze on opening (loop idle %.0f s, %d frames drawn); reopening\n", g.o.Monitor, idle.Seconds(), f)
			win.Kill(3)
		}
		if i == 10 {
			fmt.Fprintf(os.Stderr, "pane %d: %s tank, %d frames drawn in its first 10 s\n", g.o.Monitor, g.theme, f)
		}
	}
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
	if g.ready {
		fmt.Fprintln(os.Stderr, "screens changed; rebuilding the tank")
	}
	g.mine, g.monitors = mine, all
	var worldW int
	g.pane, worldW = layout(all, mine)
	g.tank = tank.Build(g.o.Seed, g.theme, tank.Pane{W: g.pane.w, H: g.pane.h, X: g.pane.x, World: worldW}, g.s.PlantDensity())
	bg := image.NewRGBA(g.tank.Water.Rect)
	draw.Draw(bg, bg.Rect, g.tank.Water, image.Point{}, draw.Src)
	sand := g.tank.Items[0]
	draw.Draw(bg, sand.Img.Rect.Add(image.Pt(sand.X, sand.Y)), sand.Img, image.Point{}, draw.Over)
	g.bg = ebiten.NewImageFromImage(bg)
	g.items = g.items[:0]
	for i, it := range g.tank.Items[1:] {
		s := scenery{x: float64(it.X), y: float64(it.Y), z: it.Z, poseX: float64(it.PoseX),
			wx: float64(g.pane.x + it.RootX), phase: float64(i) * 2.39996} // the golden angle spreads phases evenly
		if it.Poses == nil {
			s.still = ebiten.NewImageFromImage(it.Img)
		}
		if it.Open != nil {
			s.open = ebiten.NewImageFromImage(it.Open)
		}
		for _, p := range it.Poses {
			s.poses = append(s.poses, ebiten.NewImageFromImage(p))
		}
		g.items = append(g.items, s)
	}
	g.fx = newFX(g.o.Seed, g.tank, g.s.Bubbles, g.s.SpeedFactor())
	for _, it := range g.tank.Items {
		if it.Emerges {
			g.fx.emerge(it.Img, it.X, it.Y)
		}
	}
	g.jellies = nil
	if tank.Deep(g.theme) {
		g.jellies = newJellies(g.o.Seed, g.tank)
	}
	g.crab = nil
	if cx, ok := tank.CrabX(g.o.Seed, worldW); ok && cx >= g.pane.x && cx < g.pane.x+g.pane.w {
		g.crab = newCrab(g.o.Seed, cx-g.pane.x, g.pane.w)
	}

	g.world = sim.New(g.o.Seed, g.theme, float64(worldW), len(all), sim.PerScreen(g.s.Fish), g.s.SpeedFactor(), float64(tank.AnemoneX(g.o.Seed, worldW)))
	g.fed = 0 // a new world has had none of the feedings: it replays them as it catches up
	if g.flakes[0] == nil {
		g.flakes = flakeImages()
	}
	g.caughtUp = false
	fog := g.tank.Fog()
	g.fish = g.fish[:0]
	for _, grp := range g.world.Groups {
		var frames []sprite
		for _, f := range grp.Genome.Frames() {
			// fish further back fade like the plants do, and everything fades more in the deep
			amount := min(0.9, []float64{0.3, 0, 0}[grp.Layer]+tank.Murk(g.theme)*[]float64{1.6, 1.1, 0.7}[grp.Layer])
			frames = append(frames, sprite{ebiten.NewImageFromImage(f.Image(fog, amount)), f.RootX, f.RootY})
		}
		g.fish = append(g.fish, frames)
	}
	g.ready = true
	debug.FreeOSMemory() // the pixels are on the GPU now; hand the build-time memory back
}

func (g *game) Draw(screen *ebiten.Image) {
	if !g.ready {
		water := tank.WaterMat(g.theme)
		screen.Fill(palette.Mat(water)[palette.Deep])
		return
	}
	if g.world.Tick/2 == g.drawnTick {
		return // 30 fps is plenty for slow fish, and halves the work
	}
	g.drawnTick = g.world.Tick / 2
	g.frames.Add(1)
	secs := float64(g.world.Tick) / sim.TPS
	t := secs * g.s.SpeedFactor()
	screen.DrawImage(g.bg, nil)
	g.fx.drawSky(screen)
	i := 0
	upTo := func(z float64) { // scenery in front of what's drawn so far, back to front
		for ; i < len(g.items) && g.items[i].z < z; i++ {
			g.items[i].draw(screen, t)
		}
	}
	upTo(0.3)
	g.fx.drawRays(screen, secs)
	g.drawFish(screen, 0)
	upTo(0.7)
	g.drawFish(screen, 1)
	g.drawFood(screen, secs)
	for _, j := range g.jellies {
		j.draw(screen)
	}
	g.fx.drawWater(screen)
	if c := g.tank.Chest; c != nil {
		upTo(c.Z + 1e-9) // the chest, then what spills out of it in front
		g.fx.drawChest(screen)
	}
	upTo(math.Inf(1))
	g.drawFish(screen, 2)
	if g.crab != nil {
		g.crab.draw(screen, g.tank)
	}
	g.fx.drawTint(screen)
	g.fx.drawSurface(screen, t)
}

// fishY is the pane row of a fish's middle at column x and depth d: just under
// the surface at d=0, resting on the sand in front of or behind the plants at d=1.
func (g *game) fishY(x, d float64, grp sim.Group) float64 {
	halfH := grp.Genome.H / 2
	floor := float64(g.tank.Ground(min(max(int(x), 0), g.pane.w-1), tank.LayerZ[grp.Layer]))
	top := float64(g.tank.SkyH) + 4 + halfH
	return top + d*(floor-halfH-top)
}

// drawFish draws the fish swimming in layer l that are on this screen.
func (g *game) drawFish(screen *ebiten.Image, l int) {
	for gi, grp := range g.world.Groups {
		if grp.Layer != l {
			continue
		}
		for j, f := range g.world.Fish[grp.First : grp.First+grp.Size] {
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
			y := g.fishY(x, f.D, grp) + math.Round(0.7*math.Sin(f.Phase*1.3+float64(j))) // a gentle bob with the tail beat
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
