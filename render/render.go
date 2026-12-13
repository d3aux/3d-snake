// Package render turns a game state into lines of text.
package render

import (
	"sort"
	"strings"

	"snake3d/game"
)

const (
	Head  = '@'
	Body  = 'o'
	Food  = '*'
	Empty = '·'
)

// item is something to draw, already in screen coordinates.
type item struct {
	p    game.Vec3
	ch   rune
	prio int // tie-break when two items share a screen cell and depth
}

// items returns every drawable thing, ordered far-to-near so that
// drawing in order leaves the nearest one visible.
func items(g *game.Game) []item {
	var out []item
	if !g.Won {
		out = append(out, item{g.ToScreen(g.Food), Food, 2})
	}
	for i, s := range g.Snake {
		ch, prio := Body, 1
		if i == 0 {
			ch, prio = Head, 3
		}
		out = append(out, item{g.ToScreen(s), ch, prio})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].p.Z != out[j].p.Z {
			return out[i].p.Z > out[j].p.Z
		}
		return out[i].prio < out[j].prio
	})
	return out
}

// Flat draws an orthographic view straight down the depth axis. Depth
// is not shown at all: the player must rotate to discover it.
func Flat(g *game.Game) []string {
	n := g.Size
	grid := make([][]rune, n)
	for r := range grid {
		grid[r] = []rune(strings.Repeat(string(Empty), n))
	}
	for _, it := range items(g) {
		grid[n-1-it.p.Y][it.p.X] = it.ch
	}
	border := "+" + strings.Repeat("-", 2*n+1) + "+"
	lines := []string{border}
	for _, row := range grid {
		var b strings.Builder
		b.WriteString("|")
		for _, ch := range row {
			b.WriteRune(' ')
			b.WriteRune(ch)
		}
		b.WriteString(" |")
		lines = append(lines, b.String())
	}
	return append(lines, border)
}

// Iso draws an oblique projection: each step in depth shifts a point two
// columns right and one row up, and the cube's edges are drawn as a
// wireframe. Grid steps are 4 columns in X and 2 rows in Y so that
// terminal cells (about twice as tall as wide) look roughly square and
// no two cube edges overlap.
func Iso(g *game.Game) []string {
	n := g.Size
	rows, cols := 3*n-2, 6*n-5
	grid := make([][]rune, rows)
	for r := range grid {
		grid[r] = []rune(strings.Repeat(" ", cols))
	}
	proj := func(x, y, z int) (row, col int) { return 2*(n-1-y) + (n - 1 - z), 4*x + 2*z }
	set := func(x, y, z int, ch rune) {
		r, c := proj(x, y, z)
		grid[r][c] = ch
	}
	ends := []int{0, n - 1}
	// Far edges first so near edges win where they cross.
	for _, b := range []int{n - 1, 0} {
		for _, a := range ends {
			for t := 0; t < n; t++ {
				set(t, a, b, '-') // along X
				set(a, t, b, '|') // along Y
				if t < n-1 {
					r, c := proj(t, a, b)
					for k := 1; k < 4; k++ {
						grid[r][c+k] = '-'
					}
					r, c = proj(a, t, b)
					grid[r-1][c] = '|'
				}
			}
		}
	}
	for _, a := range ends {
		for _, b := range ends {
			for t := 1; t < n-1; t++ {
				set(a, b, t, '/') // along Z
			}
		}
	}
	for _, x := range ends {
		for _, y := range ends {
			for _, z := range ends {
				set(x, y, z, '+')
			}
		}
	}
	for _, it := range items(g) {
		set(it.p.X, it.p.Y, it.p.Z, it.ch)
	}
	lines := make([]string, rows)
	for i, row := range grid {
		lines[i] = strings.TrimRight(string(row), " ")
	}
	return lines
}
