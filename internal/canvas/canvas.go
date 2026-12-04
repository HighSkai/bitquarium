// Package canvas is the pixel surface every part draws on: ramp slots per
// pixel with a depth for draw order, plus the cleanup passes that make the
// result look drawn rather than generated.
package canvas

import (
	"image/color"
	"slices"

	"github.com/HighSkai/bitquarium/internal/palette"
)

type Canvas struct {
	W, H    int
	Px      []color.RGBA
	Slot    []uint8
	Mat     []uint8
	Depth   []int8
	Clipped bool // something tried to draw outside the bounds
}

func New(w, h int) *Canvas {
	n := w * h
	return &Canvas{W: w, H: h, Px: make([]color.RGBA, n), Slot: make([]uint8, n), Mat: make([]uint8, n), Depth: make([]int8, n)}
}

func (c *Canvas) In(x, y int) bool { return x >= 0 && y >= 0 && x < c.W && y < c.H }

// Filled reports whether (x, y) holds a pixel; outside the canvas counts as empty.
func (c *Canvas) Filled(x, y int) bool { return c.In(x, y) && c.Slot[y*c.W+x] != 0 }

func (c *Canvas) SlotAt(x, y int) uint8 {
	if !c.In(x, y) {
		return 0
	}
	return c.Slot[y*c.W+x]
}

// Set paints slot of material mat at (x, y) unless a nearer pixel is already there.
func (c *Canvas) Set(x, y int, mat, slot uint8, depth int8) {
	if !c.In(x, y) {
		c.Clipped = true
		return
	}
	i := y*c.W + x
	if c.Slot[i] != 0 && depth < c.Depth[i] {
		return
	}
	c.put(i, mat, slot, depth)
}

// Restyle changes the slot of an existing pixel, keeping its material and depth.
func (c *Canvas) Restyle(x, y int, slot uint8) {
	if c.Filled(x, y) {
		i := y*c.W + x
		c.put(i, c.Mat[i], slot, c.Depth[i])
	}
}

func (c *Canvas) put(i int, mat, slot uint8, depth int8) {
	c.Px[i] = palette.Mat(mat)[slot]
	c.Mat[i], c.Slot[i], c.Depth[i] = mat, slot, depth
}

func (c *Canvas) clear(i int) {
	c.Px[i] = color.RGBA{}
	c.Mat[i], c.Slot[i], c.Depth[i] = 0, 0, 0
}

// Erase clears every pixel where hide reports true.
func (c *Canvas) Erase(hide func(x, y int) bool) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if hide(x, y) {
				c.clear(y*c.W + x)
			}
		}
	}
}

// Composite draws src over dst pixel by pixel, honoring depth.
func Composite(dst, src *Canvas) {
	for i, s := range src.Slot {
		if s != 0 && (dst.Slot[i] == 0 || src.Depth[i] >= dst.Depth[i]) {
			dst.put(i, src.Mat[i], s, src.Depth[i])
		}
	}
	dst.Clipped = dst.Clipped || src.Clipped
}

// Crop returns the smallest canvas holding every filled pixel, and where its
// top-left corner was in c.
func (c *Canvas) Crop() (*Canvas, int, int) {
	x0, y0, x1, y1 := c.Bounds()
	if x1 < 0 {
		return New(0, 0), 0, 0
	}
	return c.Sub(x0, y0, x1, y1), x0, y0
}

// Bounds is the smallest rectangle holding everything drawn, corners
// inclusive; x1 is -1 if nothing is.
func (c *Canvas) Bounds() (x0, y0, x1, y1 int) {
	x0, y0, x1, y1 = c.W, c.H, -1, -1
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if c.Filled(x, y) {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	return
}

// Sub copies out the rectangle from x0, y0 to x1, y1, corners inclusive.
func (c *Canvas) Sub(x0, y0, x1, y1 int) *Canvas {
	out := New(x1-x0+1, y1-y0+1)
	for y := y0; y <= y1; y++ {
		src, dst := y*c.W+x0, (y-y0)*out.W
		copy(out.Px[dst:dst+out.W], c.Px[src:])
		copy(out.Slot[dst:dst+out.W], c.Slot[src:])
		copy(out.Mat[dst:dst+out.W], c.Mat[src:])
		copy(out.Depth[dst:dst+out.W], c.Depth[src:])
	}
	out.Clipped = c.Clipped
	return out
}

// Template is a hand-drawn sprite of ramp slots. Mid repeats, so a sprite
// stretches to any width without distorting its corners; Stretch marks the
// rows that may repeat or drop so it fits a height too.
type Template struct {
	Left, Mid, Right [][]uint8
	Stretch          []bool
}

// Fit returns t at h rows, or as close as it gets while keeping one stretch row.
func (t Template) Fit(h int) Template {
	var rows []int
	last := -1
	for i, s := range t.Stretch {
		rows = append(rows, i)
		if s {
			last = i
		}
	}
	if last < 0 {
		return t
	}
	for len(rows) > h {
		at := -1 // drop the lowest stretch row while another remains
		n := 0
		for j, i := range rows {
			if t.Stretch[i] {
				at, n = j, n+1
			}
		}
		if n < 2 {
			break
		}
		rows = append(rows[:at], rows[at+1:]...)
	}
	for len(rows) < h {
		at := slices.Index(rows, last)
		rows = slices.Insert(rows, at, last)
	}
	var out Template
	for _, i := range rows {
		out.Left = append(out.Left, t.Left[i])
		out.Mid = append(out.Mid, t.Mid[i])
		out.Right = append(out.Right, t.Right[i])
		out.Stretch = append(out.Stretch, t.Stretch[i])
	}
	return out
}

// Stamp draws t w pixels wide. Slots 1–6 paint in mat; 7, 8 and 9 paint in
// accent as shade, base and highlight, for gold bands and painted patterns.
func (t Template) Stamp(c *Canvas, x0, y0, w int, mat, accent uint8, depth int8) {
	for y := range t.Left {
		row := append([]uint8{}, t.Left[y]...)
		for len(t.Mid[y]) > 0 && len(row) < w-len(t.Right[y]) {
			row = append(row, t.Mid[y][(len(row)-len(t.Left[y]))%len(t.Mid[y])])
		}
		row = append(row, t.Right[y]...)
		for x, s := range row {
			switch {
			case s >= 7:
				c.Set(x0+x, y0+y, accent, [...]uint8{palette.Shade, palette.Base, palette.Highlight}[s-7], depth)
			case s != 0:
				c.Set(x0+x, y0+y, mat, s, depth)
			}
		}
	}
}
