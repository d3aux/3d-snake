package game

import (
	"math/rand/v2"
	"testing"
	"time"
)

func newTest(size int) *Game { return New(size, rand.New(rand.NewPCG(1, 2))) }

func TestRotationsAreOrthogonalAndCycle(t *testing.T) {
	for _, d := range []Dir{Up, Down, Left, Right} {
		g := newTest(5)
		for i := 0; i < 4; i++ {
			g.Rotate(d)
			if g.View.T().Mul(g.View) != Identity() {
				t.Fatalf("dir %v step %d: not orthogonal: %v", d, i, g.View)
			}
		}
		if g.View != Identity() {
			t.Fatalf("dir %v: four rotations gave %v", d, g.View)
		}
	}
	g := newTest(5)
	g.Rotate(Left)
	g.Rotate(Right)
	if g.View != Identity() {
		t.Fatalf("left then right gave %v", g.View)
	}
}

func TestTurnUsesView(t *testing.T) {
	g := newTest(8)
	g.Turn(Up)
	g.Step()
	if g.Dir != (Vec3{0, 1, 0}) {
		t.Fatalf("unrotated up: got %v", g.Dir)
	}

	// After a yaw right, screen-right points along world +Z
	// (x' = -z means world -Z is screen right... check via inverse).
	g = newTest(8)
	g.Rotate(Right)
	g.Turn(Up) // now heading +Y in world, perpendicular to +X
	g.Step()
	g.Turn(Right)
	g.Step()
	want := g.View.T().Apply(Vec3{1, 0, 0})
	if g.Dir != want || want.Z == 0 {
		t.Fatalf("after yaw, right should be a world Z direction; got %v want %v", g.Dir, want)
	}

	// After a pitch up, screen-up is a world Z direction.
	g = newTest(8)
	g.Rotate(Up)
	g.Turn(Up)
	g.Step()
	if g.Dir.Z == 0 || g.Dir.X != 0 || g.Dir.Y != 0 {
		t.Fatalf("after pitch, up should be along world Z; got %v", g.Dir)
	}
}

func TestReverseIgnored(t *testing.T) {
	g := newTest(8)
	g.Turn(Left) // snake heads +X; left is straight back
	g.Step()
	if g.Dir != (Vec3{1, 0, 0}) || g.Over {
		t.Fatalf("reverse should be ignored, dir=%v over=%v", g.Dir, g.Over)
	}
}

func TestWallKills(t *testing.T) {
	g := newTest(4)
	g.Food = Vec3{0, 0, 0} // keep it out of the way
	for i := 0; i < 10 && !g.Over; i++ {
		g.Step()
	}
	if !g.Over || !g.Head().In(4) {
		t.Fatalf("expected death at wall, over=%v head=%v", g.Over, g.Head())
	}
}

func TestEatGrowsAndRespawns(t *testing.T) {
	g := newTest(8)
	g.Food = g.Head().Add(g.Dir)
	n := len(g.Snake)
	g.Step()
	if len(g.Snake) != n+1 || g.Score != 1 {
		t.Fatalf("len %d score %d", len(g.Snake), g.Score)
	}
	for _, s := range g.Snake {
		if s == g.Food {
			t.Fatal("food spawned on the snake")
		}
	}
	if !g.Food.In(8) {
		t.Fatalf("food outside cube: %v", g.Food)
	}
}

func TestSelfCollision(t *testing.T) {
	g := newTest(10)
	g.Food = Vec3{0, 0, 0}
	// Make the snake long enough to hit itself in a tight loop.
	g.Snake = []Vec3{{5, 5, 5}, {4, 5, 5}, {3, 5, 5}, {2, 5, 5}, {1, 5, 5}}
	for _, d := range []Dir{Up, Left, Down} {
		g.Turn(d)
		g.Step()
	}
	if !g.Over {
		t.Fatalf("expected self collision, head=%v", g.Head())
	}
}

func TestChasingTailIsAllowed(t *testing.T) {
	g := newTest(10)
	g.Food = Vec3{0, 0, 0}
	g.Snake = []Vec3{{5, 5, 5}, {4, 5, 5}, {4, 6, 5}, {5, 6, 5}}
	g.Turn(Up) // into the tail cell, which moves away this step
	g.Step()
	if g.Over {
		t.Fatal("moving into the vacating tail should be allowed")
	}
}

func TestToScreenIsBijective(t *testing.T) {
	for _, n := range []int{4, 5} {
		g := newTest(n)
		g.Rotate(Right)
		g.Rotate(Up)
		seen := map[Vec3]bool{}
		for x := 0; x < n; x++ {
			for y := 0; y < n; y++ {
				for z := 0; z < n; z++ {
					s := g.ToScreen(Vec3{x, y, z})
					if !s.In(n) || seen[s] {
						t.Fatalf("n=%d: bad screen pos %v", n, s)
					}
					seen[s] = true
				}
			}
		}
	}
}

func TestLegend(t *testing.T) {
	g := newTest(5)
	if got := g.Legend(); got != "→ +X   ↑ +Y   depth +Z" {
		t.Fatalf("identity legend %q", got)
	}
	g.Rotate(Up)
	if got := g.Legend(); got != "→ +X   ↑ -Z   depth +Y" {
		t.Fatalf("pitched legend %q", got)
	}
}

func TestDoublePress(t *testing.T) {
	t0 := time.Unix(0, 0)
	ms := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Millisecond) }
	d := &DoublePress{Window: 250 * time.Millisecond}

	// Single press becomes a turn only after the window.
	if a := d.Press(Left, ms(0)); len(a) != 0 {
		t.Fatalf("immediate action %v", a)
	}
	if _, ok := d.Flush(ms(200)); ok {
		t.Fatal("flushed too early")
	}
	if a, ok := d.Flush(ms(300)); !ok || a != (Action{TurnAction, Left}) {
		t.Fatalf("flush: %v %v", a, ok)
	}

	// Double press rotates and leaves nothing pending.
	d.Press(Up, ms(1000))
	if a := d.Press(Up, ms(1100)); len(a) != 1 || a[0] != (Action{RotateAction, Up}) {
		t.Fatalf("double: %v", a)
	}
	if _, ok := d.Flush(ms(2000)); ok {
		t.Fatal("nothing should be pending after a rotate")
	}

	// Two different keys give two turns, in order.
	d.Press(Up, ms(3000))
	a := d.Press(Left, ms(3050))
	if len(a) != 1 || a[0] != (Action{TurnAction, Up}) {
		t.Fatalf("first of two: %v", a)
	}
	if b, ok := d.Flush(ms(3400)); !ok || b != (Action{TurnAction, Left}) {
		t.Fatalf("second of two: %v", b)
	}

	// Settle applies a pending press at once and leaves nothing behind.
	d.Press(Down, ms(4000))
	if a, ok := d.Settle(); !ok || a != (Action{TurnAction, Down}) {
		t.Fatalf("settle: %v %v", a, ok)
	}
	if _, ok := d.Settle(); ok {
		t.Fatal("settle twice should yield nothing")
	}

	// Same key, but too slow: two turns, no rotate.
	d.Press(Right, ms(5000))
	a = d.Press(Right, ms(5400))
	if len(a) != 1 || a[0].Kind != TurnAction {
		t.Fatalf("slow double: %v", a)
	}
}
