// Package tray is the part that always runs: the tray icon and menu, the idle
// watcher, and the pane processes it starts and stops.
package tray

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"fyne.io/systray"
	"golang.org/x/sys/windows"

	"github.com/HighSkai/bitquarium/internal/icon"
	"github.com/HighSkai/bitquarium/internal/settings"
	"github.com/HighSkai/bitquarium/internal/update"
	"github.com/HighSkai/bitquarium/internal/win"
)

type app struct {
	mu        sync.Mutex
	s         settings.Settings
	job       windows.Handle
	log       *os.File
	panes     int             // pane processes still running
	reopen    bool            // start the aquarium again once the current panes have exited
	resume    bool            // and keep the same tank when it does
	stopEsc   func()          // releases the global Esc hotkey
	idleStamp uint32          // input time stamp of the idle spell that last opened the aquarium
	pending   *update.Release // a newer release found by the last update check
}

func Run() {
	first := win.FirstInstance()
	if !first && slices.Contains(os.Args[1:], "--after-update") {
		for range 100 { // the old tray is still on its way out
			time.Sleep(100 * time.Millisecond)
			if first = win.FirstInstance(); first {
				break
			}
		}
	}
	if !first {
		win.SignalOpen() // launching the exe again opens the aquarium
		return
	}
	if exe, err := os.Executable(); err == nil {
		update.Cleanup(filepath.Dir(exe))
	}
	os.MkdirAll(settings.Dir(), 0o755)
	// The log is kept across restarts, so a pane's report survives the tray
	// being restarted; it starts over once it passes 256 KB.
	logPath := filepath.Join(settings.Dir(), "bitquarium.log")
	if fi, err := os.Stat(logPath); err == nil && fi.Size() > 256<<10 {
		os.Remove(logPath)
	}
	logf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		log.SetOutput(logf)
	}

	s, firstRun, err := settings.Load(settings.Path())
	if err != nil {
		log.Printf("settings: %v (using defaults)", err)
	}
	job, err := win.KillOnCloseJob()
	if err != nil {
		log.Fatalf("job object: %v", err)
	}
	a := &app{s: s, job: job, log: logf}
	if firstRun {
		if err := win.SetAutostart(true); err != nil {
			log.Printf("autostart: %v", err)
		}
		a.save()
	}
	if err := win.OnOpenSignal(a.open); err != nil {
		log.Printf("open signal: %v", err)
	}
	systray.Run(a.ready, nil) // when this returns the process exits, the job closes and any panes die with it
}

type opt[T comparable] struct {
	label string
	val   T
}

func (a *app) ready() {
	systray.SetIcon(icon.ICO(1, 2))
	systray.SetTooltip("Bitquarium")
	systray.SetOnTapped(a.open)

	onClick(systray.AddMenuItem("Open aquarium", ""), a.open)
	onClick(systray.AddMenuItem("New tank", "Make a new tank"), a.newTank)
	systray.AddSeparator()
	radio(a, "Tank", []opt[string]{{"Random", "random"}, {"Freshwater", "fresh"}, {"Amazon blackwater", "blackwater"}, {"Reef", "reef"},
		{"Kelp forest", "kelp"}, {"Shipwreck", "wreck"}, {"Under the ice", "ice"}, {"Twilight zone", "twilight"}, {"Deep sea", "deep"}}, &a.s.Tank)
	radio(a, "Fish", []opt[string]{{"Few", "few"}, {"Some", "some"}, {"Lots", "lots"}}, &a.s.Fish)
	radio(a, "Plants & coral", []opt[string]{{"Sparse", "sparse"}, {"Normal", "normal"}, {"Dense", "dense"}}, &a.s.Plants)
	radio(a, "Bubbles", []opt[string]{{"Off", "off"}, {"Some", "some"}, {"Lots", "lots"}}, &a.s.Bubbles)
	radio(a, "Speed", []opt[string]{{"Slow", "slow"}, {"Normal", "normal"}, {"Fast", "fast"}}, &a.s.Speed)
	radio(a, "Start when idle", []opt[int]{{"Off", 0}, {"1 min", 1}, {"2 min", 2}, {"5 min", 5}, {"10 min", 10}, {"15 min", 15}, {"30 min", 30}}, &a.s.IdleMinutes)
	radio(a, "Screens", []opt[string]{{"All screens", "all"}, {"Main screen only", "main"}}, &a.s.Screens)
	keep := systray.AddMenuItemCheckbox("Keep this tank", "Show the same tank every time", a.s.KeepTank)
	onClick(keep, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.s.KeepTank = !a.s.KeepTank
		setChecked(keep, a.s.KeepTank)
		a.save()
	})
	systray.AddSeparator()
	auto := systray.AddMenuItemCheckbox("Start with Windows", "", win.Autostart())
	onClick(auto, func() {
		on := !auto.Checked()
		if err := win.SetAutostart(on); err != nil {
			log.Printf("autostart: %v", err)
			return
		}
		setChecked(auto, on)
	})
	upd := systray.AddMenuItem("Check for updates ("+update.Version+")", "")
	onClick(upd, func() { a.checkForUpdate(upd) })
	onClick(systray.AddMenuItem("Quit", ""), systray.Quit)

	go a.watchIdle()
}

// checkForUpdate looks for a newer release on the first click and installs
// it on the next, so nothing is downloaded without asking.
func (a *app) checkForUpdate(item *systray.MenuItem) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	item.Disable()
	defer item.Enable()
	if rel := a.pending; rel != nil {
		item.SetTitle("Installing " + rel.Tag + "…")
		a.closeAll()
		exe, err := os.Executable()
		if err == nil {
			err = update.Apply(ctx, *rel, filepath.Dir(exe))
		}
		if err == nil {
			err = exec.Command(exe, "--after-update").Start()
		}
		if err != nil {
			log.Printf("update: %v", err)
			item.SetTitle("Update failed; see the log")
			return
		}
		systray.Quit() // the new tray takes over once this one has gone
		return
	}
	item.SetTitle("Checking for updates…")
	rel, err := update.Latest(ctx)
	switch {
	case err != nil:
		log.Printf("update check: %v", err)
		item.SetTitle("Couldn't check for updates")
	case update.Newer(rel.Tag, update.Version):
		a.pending = &rel
		item.SetTitle("Install " + rel.Tag)
	default:
		item.SetTitle("Up to date (" + update.Version + ")")
	}
}

// radio is a submenu of checkboxes where exactly one is ticked; picking one saves it to *cur.
func radio[T comparable](a *app, title string, opts []opt[T], cur *T) {
	parent := systray.AddMenuItem(title, "")
	items := make([]*systray.MenuItem, len(opts))
	for i, o := range opts {
		items[i] = parent.AddSubMenuItemCheckbox(o.label, "", o.val == *cur)
	}
	for i, it := range items {
		onClick(it, func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			*cur = opts[i].val
			a.save()
			for j, other := range items {
				setChecked(other, j == i)
			}
		})
	}
}

func onClick(it *systray.MenuItem, fn func()) {
	go func() {
		for range it.ClickedCh {
			fn()
		}
	}()
}

func setChecked(it *systray.MenuItem, on bool) {
	if on {
		it.Check()
	} else {
		it.Uncheck()
	}
}

// save writes the settings; the caller holds a.mu.
func (a *app) save() {
	if err := a.s.Save(settings.Path()); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// open starts one pane per monitor, all sharing a seed and a start time so they show one tank.
func (a *app) open() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.panes > 0 {
		return
	}
	if !a.resume && (!a.s.KeepTank || a.s.Seed == 0) {
		a.s.Seed = rand.Uint64()
		a.save()
	}
	a.resume = false
	exe, err := os.Executable()
	if err != nil {
		log.Printf("open: %v", err)
		return
	}
	exe = filepath.Join(filepath.Dir(exe), "bitquarium-scene.exe")
	n := 1
	if a.s.Screens != "main" {
		n = max(1, win.MonitorCount())
	}
	seed, start := strconv.FormatUint(a.s.Seed, 10), strconv.FormatInt(time.Now().UnixNano(), 10)
	for i := range n {
		cmd := exec.Command(exe, "--monitor", strconv.Itoa(i), "--seed", seed, "--start", start, "--screens", a.s.Screens)
		if a.log != nil {
			cmd.Stderr = a.log
		}
		if err := cmd.Start(); err != nil {
			log.Printf("pane %d: %v", i, err)
			continue
		}
		if err := win.AddToJob(a.job, cmd.Process.Pid); err != nil {
			log.Printf("pane %d job: %v", i, err)
		}
		a.panes++
		go a.wait(cmd)
	}
	if a.panes > 0 {
		var ok bool
		if a.stopEsc, ok = win.OnEscape(a.closeAll); !ok {
			log.Print("Esc hotkey is taken by another app; Esc only works in a focused pane")
		}
	}
}

// wait treats any pane exiting (Esc or a crash) as the end of the aquarium.
func (a *app) wait(cmd *exec.Cmd) {
	err := cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 3 { // the pane slept and lost its place; same tank, fresh clock
		a.mu.Lock()
		a.reopen, a.resume = true, true
		a.mu.Unlock()
	} else if err != nil {
		log.Printf("pane exited: %v", err)
	}
	a.closeAll()
	a.mu.Lock()
	a.panes--
	reopen := a.panes == 0 && a.reopen
	if a.panes == 0 {
		a.stopEsc()
		a.reopen = false
	}
	a.mu.Unlock()
	if reopen {
		a.open()
	}
}

func (a *app) closeAll() { windows.TerminateJobObject(a.job, 0) }

func (a *app) newTank() {
	a.mu.Lock()
	a.s.Seed = rand.Uint64()
	a.save()
	running := a.panes > 0
	a.reopen = running
	a.mu.Unlock()
	if running {
		a.closeAll()
	} else {
		a.open()
	}
}

// watchIdle is the only background work: one look at the idle clock every 10 seconds.
func (a *app) watchIdle() {
	for range time.Tick(10 * time.Second) {
		idle, stamp := win.Idle()
		st := win.NotificationState()
		a.mu.Lock()
		open, mins, last := a.panes > 0, a.s.IdleMinutes, a.idleStamp
		a.mu.Unlock()
		switch {
		case open && st == win.QunsNotPresent:
			a.closeAll() // the PC locked: don't keep drawing behind the lock screen
		case !open && mins > 0 && idle >= time.Duration(mins)*time.Minute && stamp != last &&
			(st == win.QunsAcceptsNotifications || st == win.QunsQuietTime): // not during games, fullscreen video or presentations
			a.mu.Lock()
			a.idleStamp = stamp // once per idle spell, so a crashing pane can't relaunch in a loop
			a.mu.Unlock()
			a.open()
		}
	}
}
