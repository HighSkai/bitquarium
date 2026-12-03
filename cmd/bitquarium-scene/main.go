// Command bitquarium-scene draws the aquarium on one monitor. The tray starts
// one per monitor. It is its own exe because Ebitengine sets up graphics as soon
// as it loads, which would cost the always-running tray ~50 MB.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/HighSkai/bitquarium/internal/scene"
)

func main() {
	monitor := flag.Int("monitor", 0, "monitor index; 0 is the main screen")
	seed := flag.Uint64("seed", 1, "tank seed")
	start := flag.Int64("start", 0, "start time shared by all panes, in Unix nanoseconds (0 = now)")
	screens := flag.String("screens", "all", "all or main")
	flag.Parse()

	if *start == 0 {
		*start = time.Now().UnixNano()
	}
	err := scene.Run(scene.Options{Monitor: *monitor, Seed: *seed, Start: *start, MainOnly: *screens == "main"})
	if errors.Is(err, scene.ErrResync) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3) // the tray restarts the aquarium on the same tank
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "scene:", err)
		os.Exit(1)
	}
}
