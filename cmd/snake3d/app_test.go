package main

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"snake3d/game"
	"snake3d/render"
)

// t0 is an arbitrary fixed start time so double-tap timing is exact.
var t0 = time.Unix(1_000_000, 0)

func ms(n int) time.Time { return t0.Add(time.Duration(n) * time.Millisecond) }

// newTestApp builds an app on an in-memory terminal. The snake starts at
// the centre of an 8-cube heading +X: head (4,4,4), so the fourth step
// hits the wall. Food is parked in a corner, out of the way.
func newTestApp(t *testing.T, tutorial bool) (*app, tcell.SimulationScreen) {
	t.Helper()
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	scr.SetSize(100, 40)
	t.Cleanup(scr.Fini)
	a := newApp(scr, config{
		size:     8,
		speed:    300 * time.Millisecond,
		window:   250 * time.Millisecond,
		tutorial: tutorial,
		mode:     "flat",
		draw:     render.Flat,
		rng:      rand.New(rand.NewPCG(1, 2)),
	})
	a.g.Food = game.Vec3{X: 0, Y: 0, Z: 0}
	a.paint() // what run() does first
	return a, scr
}

func arrowKey(k tcell.Key) *tcell.EventKey { return tcell.NewEventKey(k, 0, tcell.ModNone) }
func runeKey(r rune) *tcell.EventKey       { return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone) }

// screenText returns what the terminal is actually displaying.
func screenText(scr tcell.SimulationScreen) string {
	cells, w, h := scr.GetContents()
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if r := cells[y*w+x].Runes; len(r) > 0 {
				b.WriteRune(r[0])
			} else {
				b.WriteRune(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// assertScreenMatchesGame checks the displayed board is the current state.
func assertScreenMatchesGame(t *testing.T, a *app, scr tcell.SimulationScreen) {
	t.Helper()
	text := screenText(scr)
	for _, line := range a.cfg.draw(a.g) {
		if !strings.Contains(text, line) {
			t.Fatalf("screen is stale: missing board line %q\n%s", line, text)
		}
	}
}

func head(a *app) game.Vec3 { return a.g.Head() }

// ---------------------------------------------------------------- redraw

func TestRedraw_IdlePollDoesNotRepaint(t *testing.T) {
	for _, tutorial := range []bool{false, true} {
		a, _ := newTestApp(t, tutorial)
		before := a.paints
		for i := 1; i <= 50; i++ { // one second of 20ms polls
			a.onPoll(ms(20 * i))
		}
		if a.paints != before {
			t.Errorf("tutorial=%v: idle polls repainted %d times", tutorial, a.paints-before)
		}
	}
}

func TestRedraw_ReleasedTurnRepaintsOnce(t *testing.T) {
	a, _ := newTestApp(t, false)
	a.onEvent(arrowKey(tcell.KeyUp), ms(0))
	afterKey := a.paints

	a.onPoll(ms(100)) // still inside the double-tap window
	if a.paints != afterKey {
		t.Fatal("poll inside the window should not repaint")
	}
	a.onPoll(ms(300)) // window over: the tap is released as a turn
	if a.paints != afterKey+1 {
		t.Fatalf("releasing the turn should repaint once, got %d", a.paints-afterKey)
	}
	a.onPoll(ms(320))
	if a.paints != afterKey+1 {
		t.Fatal("nothing pending any more, poll should not repaint")
	}
}

func TestRedraw_EveryStepTickRepaintsWithNewState(t *testing.T) {
	a, scr := newTestApp(t, false)
	for i := 0; i < 3; i++ {
		before := a.paints
		a.onStep()
		if a.paints != before+1 {
			t.Fatalf("step %d: expected one repaint, got %d", i, a.paints-before)
		}
		assertScreenMatchesGame(t, a, scr)
	}
}

func TestRedraw_PausedStepTicksDoNotRepaint(t *testing.T) {
	a, scr := newTestApp(t, false)
	a.onEvent(runeKey('p'), ms(0))
	if !strings.Contains(screenText(scr), "Paused") {
		t.Fatal("pause message not shown")
	}
	before, pos := a.paints, head(a)
	for i := 0; i < 5; i++ {
		a.onStep()
	}
	if a.paints != before || head(a) != pos {
		t.Fatalf("paused: repaints=%d, head moved %v -> %v", a.paints-before, pos, head(a))
	}
}

func TestRedraw_DoubleTapRotatesAndRepaints(t *testing.T) {
	a, scr := newTestApp(t, false)
	a.onEvent(arrowKey(tcell.KeyRight), ms(0))
	a.onEvent(arrowKey(tcell.KeyRight), ms(100))
	if a.g.View == game.Identity() {
		t.Fatal("double tap did not rotate")
	}
	if !strings.Contains(screenText(scr), a.g.Legend()) {
		t.Fatal("axes line not redrawn after rotation")
	}
	assertScreenMatchesGame(t, a, scr)
}

// ------------------------------------------------------- step progression

func TestStep_RealTimeUsesSpeedAndIgnoresSpace(t *testing.T) {
	a, _ := newTestApp(t, false)
	every, ok := a.stepEvery()
	if !ok || every != 300*time.Millisecond {
		t.Fatalf("real-time step interval = %v, %v; want 300ms, true", every, ok)
	}
	pos := head(a)
	a.onEvent(runeKey(' '), ms(0))
	if head(a) != pos {
		t.Fatal("space should not move the snake in real-time mode")
	}
	a.onStep()
	if want := pos.Add(game.Vec3{X: 1}); head(a) != want {
		t.Fatalf("step tick: head %v, want %v", head(a), want)
	}
}

func TestStep_TutorialHasNoTimerAndSpaceSteps(t *testing.T) {
	a, scr := newTestApp(t, true)
	if _, ok := a.stepEvery(); ok {
		t.Fatal("tutorial mode must not have a step timer")
	}
	if !strings.Contains(screenText(scr), "tutorial") {
		t.Fatal("mode label should mention tutorial")
	}
	pos := head(a)
	for i := 1; i <= 3; i++ {
		a.onEvent(runeKey(' '), ms(i))
		if want := pos.Add(game.Vec3{X: i}); head(a) != want {
			t.Fatalf("after %d spaces: head %v, want %v", i, head(a), want)
		}
		assertScreenMatchesGame(t, a, scr)
	}
	a.onEvent(runeKey('p'), ms(10))
	if a.paused {
		t.Fatal("p should do nothing in tutorial mode")
	}
}

func TestStep_TutorialSpaceAppliesPendingTurnFirst(t *testing.T) {
	a, _ := newTestApp(t, true)
	pos := head(a)
	a.onEvent(arrowKey(tcell.KeyUp), ms(0))
	a.onEvent(runeKey(' '), ms(50)) // well inside the 250ms window
	if want := pos.Add(game.Vec3{Y: 1}); head(a) != want {
		t.Fatalf("turn should apply before the step: head %v, want %v", head(a), want)
	}
	a.onPoll(ms(400))
	if want := pos.Add(game.Vec3{Y: 1}); head(a) != want || a.g.Dir != (game.Vec3{Y: 1}) {
		t.Fatal("the settled tap must not be applied a second time")
	}
}

// TestStep_RunLoopTiming drives the real loop with real timers: in
// real-time mode the snake advances on its own at --speed; in tutorial
// mode it does not move at all without space.
func TestStep_RunLoopTiming(t *testing.T) {
	if testing.Short() {
		t.Skip("uses real timers")
	}
	for _, tc := range []struct {
		name     string
		tutorial bool
		min, max int
	}{
		{"real-time", false, 2, 7}, // 25ms steps over ~150ms ≈ 6, with slack for slow machines
		{"tutorial", true, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newTestApp(t, tc.tutorial)
			a.cfg.speed = 25 * time.Millisecond
			a.g = game.New(16, a.cfg.rng) // room for 7 steps before the wall
			a.g.Food = game.Vec3{}
			start := head(a)

			events := make(chan tcell.Event)
			poll := time.NewTicker(20 * time.Millisecond)
			defer poll.Stop()
			var stepC <-chan time.Time
			if every, ok := a.stepEvery(); ok {
				step := time.NewTicker(every)
				defer step.Stop()
				stepC = step.C
			}
			done := make(chan struct{})
			go func() { a.run(events, poll.C, stepC); close(done) }()

			time.Sleep(150 * time.Millisecond)
			events <- runeKey('q')
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("run did not return after q")
			}
			if moved := head(a).X - start.X; moved < tc.min || moved > tc.max || a.g.Over {
				t.Fatalf("moved %d cells (over=%v), want %d..%d", moved, a.g.Over, tc.min, tc.max)
			}
		})
	}
}

// ------------------------------------------------------------- game over

func TestGameOver_RealTime(t *testing.T) {
	a, scr := newTestApp(t, false)
	for i := 0; i < 3; i++ {
		a.onStep()
	}
	if a.g.Over {
		t.Fatal("died too early")
	}
	before := a.paints
	a.onStep() // into the wall
	if !a.g.Over {
		t.Fatal("expected game over at the wall")
	}
	if a.paints != before+1 || !strings.Contains(screenText(scr), "Game over") {
		t.Fatal("the fatal tick must repaint and show the game-over message")
	}
	assertGameFrozen(t, a)
}

func TestGameOver_Tutorial(t *testing.T) {
	a, scr := newTestApp(t, true)
	for i := 0; i < 4; i++ {
		a.onEvent(runeKey(' '), ms(i))
	}
	if !a.g.Over || !strings.Contains(screenText(scr), "Game over") {
		t.Fatal("expected game over at the wall, shown on screen")
	}
	assertGameFrozen(t, a)
}

// assertGameFrozen checks that after game over nothing moves the snake
// or repaints, apart from keys, and that r starts a fresh game.
func assertGameFrozen(t *testing.T, a *app) {
	t.Helper()
	pos, dir := head(a), a.g.Dir

	before := a.paints
	for i := 0; i < 5; i++ {
		a.onStep()
		a.onPoll(ms(10_000 + 20*i))
	}
	if a.paints != before {
		t.Fatalf("step ticks/polls after game over repainted %d times", a.paints-before)
	}

	a.onEvent(arrowKey(tcell.KeyUp), ms(20_000))
	a.onPoll(ms(21_000))
	a.onEvent(runeKey(' '), ms(21_100))
	a.onEvent(runeKey('p'), ms(21_200))
	if head(a) != pos || a.g.Dir != dir || a.paused {
		t.Fatal("arrows, space and p must do nothing after game over")
	}

	a.onEvent(runeKey('r'), ms(22_000))
	if a.g.Over || a.g.Score != 0 || len(a.g.Snake) != 3 {
		t.Fatalf("r should start a new game: over=%v score=%d len=%d", a.g.Over, a.g.Score, len(a.g.Snake))
	}
	scr := a.scr.(tcell.SimulationScreen)
	if strings.Contains(screenText(scr), "Game over") {
		t.Fatal("game-over message should be gone after restart")
	}
}

func TestQuitKeys(t *testing.T) {
	a, _ := newTestApp(t, false)
	for _, ev := range []*tcell.EventKey{runeKey('q'), arrowKey(tcell.KeyEscape), arrowKey(tcell.KeyCtrlC)} {
		if !a.onEvent(ev, ms(0)) {
			t.Fatalf("%v should quit", ev.Name())
		}
	}
}
