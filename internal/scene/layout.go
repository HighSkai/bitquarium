package scene

import (
	"cmp"
	"math"
	"slices"

	"github.com/HighSkai/bitquarium/internal/win"
)

// targetHeight is the canvas height every pane aims for; it sets how big a pixel is.
const targetHeight = 270

// pane is one monitor's canvas: its size in canvas pixels, how many screen
// pixels each one covers, and where its left edge sits in the world.
type pane struct{ w, h, scale, x int }

// paneSize picks a whole-number scale so pixels stay square and sharp, then
// rounds the canvas up to cover the screen (the overhang is under one pixel).
func paneSize(r win.Rect) pane {
	pw, ph := int(r.Right-r.Left), int(r.Bottom-r.Top)
	s := max(1, int(math.Round(float64(ph)/targetHeight)))
	return pane{w: (pw + s - 1) / s, h: (ph + s - 1) / s, scale: s}
}

// layout lines up every monitor left to right into one wide world and
// returns mine's pane with its offset, plus the world width.
// shortcut: stacked monitors are treated as if they sat side by side; upgrade if someone stacks screens.
func layout(all []win.Rect, mine win.Rect) (pane, int) {
	me := paneSize(mine)
	if !slices.Contains(all, mine) {
		return me, me.w
	}
	sorted := slices.Clone(all)
	slices.SortFunc(sorted, func(a, b win.Rect) int { return cmp.Or(cmp.Compare(a.Left, b.Left), cmp.Compare(a.Top, b.Top)) })
	world := 0
	for _, r := range sorted {
		if r == mine {
			me.x = world
		}
		world += paneSize(r).w
	}
	return me, world
}
