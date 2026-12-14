package main

import (
	"math/rand/v2"
	"time"

	"github.com/gdamore/tcell/v2"

	"snake3d/game"
)

// config is everything decided by the command-line flags.
type config struct {
	size     int
	speed    time.Duration // time per step in real-time mode
	window   time.Duration // double-tap window
	tutorial bool
	mode     string                    // "flat" or "isometric"
	draw     func(*game.Game) []string // board renderer for that view
	rng      *rand.Rand
}

// app is the running terminal game: state plus the rules for when the
// snake moves and when the screen is redrawn. It does not start timers
// or read the terminal itself, so tests can drive it directly.
type app struct {
	cfg    config
	scr    tcell.Screen
	g      *game.Game
	dp     *game.DoublePress
	paused bool
	paints int // number of redraws, for tests
}

func newApp(scr tcell.Screen, cfg config) *app {
	return &app{
		cfg: cfg,
		scr: scr,
		g:   game.New(cfg.size, cfg.rng),
		dp:  &game.DoublePress{Window: cfg.window},
	}
}

// stepEvery returns how often the snake moves on its own, and false in
// tutorial mode, where it moves only when the player presses space.
func (a *app) stepEvery() (time.Duration, bool) {
	if a.cfg.tutorial {
		return 0, false
	}
	return a.cfg.speed, true
}

func (a *app) modeLabel() string {
	if a.cfg.tutorial {
		return a.cfg.mode + ", tutorial"
	}
	return a.cfg.mode
}

func (a *app) paint() {
	a.paints++
	show(a.scr, a.g, a.modeLabel(), a.cfg.tutorial, a.paused, a.cfg.draw(a.g))
}

// onEvent handles terminal input. It reports whether the player quit.
func (a *app) onEvent(ev tcell.Event, now time.Time) (quit bool) {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.scr.Sync()
	case *tcell.EventKey:
		if d, ok := arrow(ev.Key()); ok {
			if !a.g.Over && !a.paused {
				for _, act := range a.dp.Press(d, now) {
					a.g.Apply(act)
				}
			}
			break
		}
		switch {
		case ev.Key() == tcell.KeyEscape, ev.Key() == tcell.KeyCtrlC, ev.Rune() == 'q':
			return true
		case ev.Rune() == ' ' && a.cfg.tutorial && !a.g.Over:
			// Commit any pending single tap before moving, so a turn
			// followed quickly by space isn't applied late.
			if act, ok := a.dp.Settle(); ok {
				a.g.Apply(act)
			}
			a.g.Step()
		case ev.Rune() == 'p' && !a.g.Over && !a.cfg.tutorial:
			a.paused = !a.paused
		case ev.Rune() == 'r' && a.g.Over:
			a.g = game.New(a.cfg.size, a.cfg.rng)
			a.dp.Reset()
		}
	}
	a.paint()
	return false
}

// onPoll runs on the 20ms poll. It only redraws when it releases a
// pending single tap as a turn; otherwise it would repaint 50 times a
// second for nothing.
func (a *app) onPoll(now time.Time) {
	act, ok := a.dp.Flush(now)
	if !ok {
		return
	}
	if !a.g.Over && !a.paused {
		a.g.Apply(act)
	}
	a.paint()
}

// onStep runs on each real-time step tick. Paused or finished games
// don't move or redraw. The check happens before stepping, so the tick
// that ends the game still redraws to show the game-over screen.
func (a *app) onStep() {
	if a.paused || a.g.Over {
		return
	}
	a.g.Step()
	a.paint()
}

// run is the main loop. A nil step channel (tutorial mode) never fires.
func (a *app) run(events <-chan tcell.Event, poll, step <-chan time.Time) {
	a.paint()
	for {
		select {
		case ev := <-events:
			if a.onEvent(ev, time.Now()) {
				return
			}
		case now := <-poll:
			a.onPoll(now)
		case <-step:
			a.onStep()
		}
	}
}
