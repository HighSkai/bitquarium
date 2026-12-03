// Package settings is the JSON file the tray menu writes and the panes read.
package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Settings struct {
	Tank        string `json:"tank"`    // random, fresh, reef, twilight, deep
	Fish        string `json:"fish"`    // few, some, lots
	Plants      string `json:"plants"`  // sparse, normal, dense
	Bubbles     string `json:"bubbles"` // off, some, lots
	Speed       string `json:"speed"`   // slow, normal, fast
	IdleMinutes int    `json:"idleMinutes"`
	Screens     string `json:"screens"` // all, main
	KeepTank    bool   `json:"keepTank"`
	Seed        uint64 `json:"seed"` // the last tank shown, reused when KeepTank is on
}

func Default() Settings {
	return Settings{Tank: "random", Fish: "some", Plants: "normal", Bubbles: "some", Speed: "normal", IdleMinutes: 5, Screens: "all"}
}

// Dir is %APPDATA%\Bitquarium, which also holds the log.
func Dir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "Bitquarium")
}

func Path() string { return filepath.Join(Dir(), "settings.json") }

// Load returns the saved settings over the defaults. first is true when no file exists yet.
// A damaged file falls back to the defaults rather than stopping the app.
func Load(path string) (s Settings, first bool, err error) {
	s = Default()
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, true, nil
	}
	if err != nil {
		return s, false, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Default(), false, err
	}
	return s, false, nil
}

// Save writes to a temp file and renames it over the old one, so a pane
// starting mid-write never reads half a file.
func (s Settings) Save(path string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// SpeedFactor scales swimming, sway and bubbles.
func (s Settings) SpeedFactor() float64 {
	switch s.Speed {
	case "slow":
		return 0.6
	case "fast":
		return 1.5
	}
	return 1
}

// PlantDensity scales how many plants and corals each screen gets.
func (s Settings) PlantDensity() float64 {
	switch s.Plants {
	case "sparse":
		return 0.5
	case "dense":
		return 1.6
	}
	return 1
}
