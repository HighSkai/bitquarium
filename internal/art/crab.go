package art

import (
	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// crabBody is the blocky crab: a wide body with two upright eye slots
// (the dots) and a claw stub out each side.
var crabBody = []string{
	"..############..",
	"..##.######.##..",
	"..##.######.##..",
	"################",
	"..############..",
}

// crabLegs are its four legs, standing and mid-step.
var crabLegs = [2][]string{
	{"...#.#....#.#...", "...#.#....#.#..."},
	{"...#.#....#.#...", "..#...#..#...#.."},
}

// Crab returns the crab standing and mid-step. Each sprite's root is the
// middle of its feet.
func Crab() [2]Sprite {
	mat, eye := palette.ID("crab"), palette.ID("porcelain")
	var out [2]Sprite
	for f, legs := range crabLegs {
		rows := append(append([]string{}, crabBody...), legs...)
		c := canvas.New(16, len(rows))
		for y, row := range rows {
			for x, ch := range row {
				slot := palette.Base
				switch {
				case ch == '.' && y >= 1 && y <= 2 && (x == 4 || x == 11):
					c.Set(x, y, eye, palette.Highlight, 1)
					continue
				case ch != '#':
					continue
				case y == 0:
					slot = palette.Light
				case y >= 4:
					slot = palette.Shade
				}
				c.Set(x, y, mat, slot, 0)
			}
		}
		canvas.Outline(c)
		out[f] = Sprite{C: c, RootX: 8, RootY: len(rows)}
	}
	return out
}
