// Package game holds the rules of 3D snake. It performs no I/O, so any
// frontend (terminal, web, ...) can drive it.
package game

import (
	"fmt"
	"math/rand/v2"
)

// Dir is one of the four on-screen arrow directions.
type Dir int

const (
	Up Dir = iota
	Down
	Left
	Right
)

func (d Dir) screenVec() Vec3 {
	switch d {
	case Up:
		return Vec3{0, 1, 0}
	case Down:
		return Vec3{0, -1, 0}
	case Left:
		return Vec3{-1, 0, 0}
	default:
		return Vec3{1, 0, 0}
	}
}

// Game is the full state of one round.
type Game struct {
	Size  int
	Snake []Vec3 // world coordinates, head first
	Dir   Vec3   // world direction the snake moved on the last step
	Food  Vec3
	View  Mat3 // world -> screen rotation (about the cube centre)
	Score int
	Over  bool
	Won   bool

	next Vec3
	rng  *rand.Rand
}

// New starts a game on a size^3 cube. size must be at least 4.
func New(size int, rng *rand.Rand) *Game {
	c := size / 2
	g := &Game{
		Size:  size,
		Snake: []Vec3{{c, c, c}, {c - 1, c, c}, {c - 2, c, c}},
		Dir:   Vec3{1, 0, 0},
		View:  Identity(),
		rng:   rng,
	}
	g.next = g.Dir
	g.spawnFood()
	return g
}

// Head returns the snake's head position.
func (g *Game) Head() Vec3 { return g.Snake[0] }

// Turn steers the snake toward an on-screen direction. The direction is
// translated into world space using the current view. Reversing into
// the snake's own neck is ignored. Takes effect on the next Step.
func (g *Game) Turn(d Dir) {
	w := g.View.T().Apply(d.screenVec())
	if w == g.Dir.Neg() {
		return
	}
	g.next = w
}

// Rotate spins the view 90° in the direction of the arrow: Left/Right
// about the screen's vertical axis, Up/Down about its horizontal axis.
func (g *Game) Rotate(d Dir) {
	var r Mat3
	switch d {
	case Right:
		r = yawRight
	case Left:
		r = yawRight.T()
	case Up:
		r = pitchUp
	default:
		r = pitchUp.T()
	}
	g.View = r.Mul(g.View)
}

// Step advances the snake one cell.
func (g *Game) Step() {
	if g.Over {
		return
	}
	g.Dir = g.next
	head := g.Head().Add(g.Dir)
	if !head.In(g.Size) {
		g.Over = true
		return
	}
	grow := head == g.Food
	body := g.Snake
	if !grow {
		body = body[:len(body)-1] // the tail moves out of the way
	}
	for _, s := range body {
		if s == head {
			g.Over = true
			return
		}
	}
	if grow {
		g.Snake = append([]Vec3{head}, g.Snake...)
		g.Score++
		g.spawnFood()
	} else {
		copy(g.Snake[1:], g.Snake[:len(g.Snake)-1])
		g.Snake[0] = head
	}
}

func (g *Game) spawnFood() {
	occupied := make(map[Vec3]bool, len(g.Snake))
	for _, s := range g.Snake {
		occupied[s] = true
	}
	var free []Vec3
	for x := 0; x < g.Size; x++ {
		for y := 0; y < g.Size; y++ {
			for z := 0; z < g.Size; z++ {
				if p := (Vec3{x, y, z}); !occupied[p] {
					free = append(free, p)
				}
			}
		}
	}
	if len(free) == 0 {
		g.Won, g.Over = true, true
		return
	}
	g.Food = free[g.rng.IntN(len(free))]
}

// ToScreen maps a world cell to screen cell coordinates in [0,Size)^3,
// where screen Z is depth (0 = nearest the viewer).
func (g *Game) ToScreen(p Vec3) Vec3 {
	n1 := g.Size - 1
	// Work in doubled, centred coordinates so the rotation stays exact
	// for even sizes (whose centre falls between cells).
	q := g.View.Apply(Vec3{2*p.X - n1, 2*p.Y - n1, 2*p.Z - n1})
	return Vec3{(q.X + n1) / 2, (q.Y + n1) / 2, (q.Z + n1) / 2}
}

// Legend describes which world axis currently lies along each screen
// axis, e.g. "→ +X   ↑ +Z   depth -Y".
func (g *Game) Legend() string {
	name := func(row [3]int) string {
		for j, v := range row {
			if v != 0 {
				sign := "+"
				if v < 0 {
					sign = "-"
				}
				return sign + string("XYZ"[j])
			}
		}
		return "?"
	}
	return fmt.Sprintf("→ %s   ↑ %s   depth %s", name(g.View[0]), name(g.View[1]), name(g.View[2]))
}
