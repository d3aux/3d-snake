package render

import (
	"math/rand/v2"
	"strings"
	"testing"

	"snake3d/game"
)

func fixture() *game.Game {
	g := game.New(4, rand.New(rand.NewPCG(1, 2)))
	g.Snake = []game.Vec3{{X: 2, Y: 1, Z: 3}, {X: 1, Y: 1, Z: 3}, {X: 0, Y: 1, Z: 3}}
	g.Food = game.Vec3{X: 3, Y: 3, Z: 0}
	return g
}

func TestFlatSnapshot(t *testing.T) {
	got := strings.Join(Flat(fixture()), "\n")
	want := strings.Join([]string{
		"+---------+",
		"| · · · * |",
		"| · · · · |",
		"| o o @ · |",
		"| · · · · |",
		"+---------+",
	}, "\n")
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFlatNearestWins(t *testing.T) {
	g := fixture()
	g.Food = game.Vec3{X: 2, Y: 1, Z: 0} // same screen cell as the head, but nearer
	if line := Flat(g)[3]; line != "| o o * · |" {
		t.Fatalf("nearer food should hide the head: %q", line)
	}
}

func TestIsoSnapshot(t *testing.T) {
	got := strings.Join(Iso(fixture()), "\n")
	want := strings.Join([]string{
		"      +-----------+",
		"    / |         / |",
		"  /   |       /   |",
		"+-----------*     |",
		"|     o   o | @   |",
		"|     |     |     |",
		"|     +-----|-----+",
		"|   /       |   /",
		"| /         | /",
		"+-----------+",
	}, "\n")
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestRotationChangesFlatView(t *testing.T) {
	g := fixture()
	before := strings.Join(Flat(g), "\n")
	g.Rotate(game.Right)
	if strings.Join(Flat(g), "\n") == before {
		t.Fatal("rotation did not change the view")
	}
}
