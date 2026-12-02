package canvas

import (
	"fmt"
	"strings"
	"testing"

	"github.com/HighSkai/bitquarium/internal/palette"
)

// grid builds a canvas from rows of material digits ('.' is empty).
func grid(rows ...string) *Canvas {
	c := New(len(rows[0]), len(rows))
	for y, row := range rows {
		for x, ch := range row {
			if ch != '.' {
				c.Set(x, y, uint8(ch-'0'), palette.Base, 0)
			}
		}
	}
	return c
}

func dump(c *Canvas) string {
	var b strings.Builder
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if c.Filled(x, y) {
				b.WriteByte('0' + c.Mat[y*c.W+x])
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestThinDropsLCorners(t *testing.T) {
	c := grid(
		"11...",
		".1...",
		".111.",
	)
	Thin(c)
	want := "1....\n.1...\n..11.\n"
	if got := dump(c); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

func TestTemplateFit(t *testing.T) {
	tpl := Template{
		Left:    [][]uint8{{1}, {2}, {3}, {4}},
		Mid:     make([][]uint8, 4),
		Right:   make([][]uint8, 4),
		Stretch: []bool{false, true, true, false},
	}
	for h, want := range map[int]string{3: "[[1] [2] [4]]", 1: "[[1] [2] [4]]", 4: "[[1] [2] [3] [4]]", 6: "[[1] [2] [3] [3] [3] [4]]"} {
		if got := fmt.Sprint(tpl.Fit(h).Left); got != want {
			t.Errorf("Fit(%d) = %s, want %s", h, got, want)
		}
	}
}

func TestDespeckle(t *testing.T) {
	c := grid(
		"1....",
		".....",
		"22222",
		"22322",
		"22222",
	)
	Despeckle(c)
	want := ".....\n.....\n22222\n22222\n22222\n"
	if got := dump(c); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}
