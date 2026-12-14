// Command snake3d plays Snake inside a cube in the terminal.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"

	"snake3d/game"
	"snake3d/render"
)

const usageHeader = `snake3d: Snake inside a cube, played in the terminal.

The snake and the food each have an (x, y, z) position. You eat only when
the head reaches the food's exact cell. The screen shows two axes at a
time, so rotate the world to see the third.

Usage: snake3d [--flat | --isometric] [--tutorial] [options]

Gameplays:
  Views (pick one):
    --flat        Looks straight down one axis. Depth is hidden entirely;
                  when things overlap on screen, the nearer one is drawn.
                  This is the default.
    --isometric   Draws the cube as a wireframe at an angle so all three
                  axes are partly visible. Easier to read, but positions
                  can still be ambiguous.
  Pace (combine with either view):
    (default)     Real time: the snake moves one cell every --speed ms.
    --tutorial    Step mode: the snake moves only when you press space,
                  so you can take your time working out where things are.

Controls:
  arrow, single tap   turn the snake toward that on-screen direction
  arrow, double tap   rotate the world 90° (←/→ about the vertical screen
                      axis, ↑/↓ about the horizontal one)
  space               move one step (--tutorial only)
  p                   pause (real-time only)
  r                   restart after game over
  q / Esc             quit

Options:
`

func main() {
	flat := flag.Bool("flat", false, "flat orthographic view, no depth cue (default)")
	iso := flag.Bool("isometric", false, "oblique wireframe view of the cube")
	tutorial := flag.Bool("tutorial", false, "step mode: the snake moves only when you press space")
	size := flag.Int("size", 8, "cube edge length (4-16)")
	speed := flag.Int("speed", 300, "milliseconds per snake step (ignored with --tutorial)")
	seed := flag.Uint64("seed", 0, "random seed for food placement (0 = random)")
	window := flag.Int("double", 250, "double-tap window in milliseconds")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), usageHeader)
		flag.PrintDefaults()
	}
	flag.Parse()

	if *flat && *iso {
		fail("choose only one of --flat and --isometric")
	}
	if *size < 4 || *size > 16 {
		fail("--size must be between 4 and 16")
	}
	if *speed < 30 {
		fail("--speed must be at least 30")
	}
	s := *seed
	if s == 0 {
		s = uint64(time.Now().UnixNano())
	}
	mode, draw := "flat", render.Flat
	if *iso {
		mode, draw = "isometric", render.Iso
	}

	scr, err := tcell.NewScreen()
	if err != nil {
		fail(err.Error())
	}
	if err := scr.Init(); err != nil {
		fail(err.Error())
	}
	defer scr.Fini()

	rng := rand.New(rand.NewPCG(s, s^0x9e3779b97f4a7c15))
	g := game.New(*size, rng)
	dp := &game.DoublePress{Window: time.Duration(*window) * time.Millisecond}
	paused := false

	events := make(chan tcell.Event)
	go func() {
		for {
			ev := scr.PollEvent()
			if ev == nil {
				return
			}
			events <- ev
		}
	}()

	// In tutorial mode there is no step ticker: a nil channel never fires.
	var stepC <-chan time.Time
	if !*tutorial {
		step := time.NewTicker(time.Duration(*speed) * time.Millisecond)
		defer step.Stop()
		stepC = step.C
	} else {
		mode += ", tutorial"
	}
	poll := time.NewTicker(20 * time.Millisecond)
	defer poll.Stop()

	paint := func() { show(scr, g, mode, *tutorial, paused, draw(g)) }
	paint()
	for {
		changed := true
		select {
		case ev := <-events:
			switch ev := ev.(type) {
			case *tcell.EventResize:
				scr.Sync()
			case *tcell.EventKey:
				if d, ok := arrow(ev.Key()); ok {
					if !g.Over && !paused {
						for _, a := range dp.Press(d, time.Now()) {
							g.Apply(a)
						}
					}
					break
				}
				switch {
				case ev.Key() == tcell.KeyEscape, ev.Key() == tcell.KeyCtrlC, ev.Rune() == 'q':
					return
				case ev.Rune() == ' ' && *tutorial && !g.Over:
					// Commit any pending single tap before moving, so a
					// turn followed quickly by space isn't applied late.
					if a, ok := dp.Settle(); ok {
						g.Apply(a)
					}
					g.Step()
				case ev.Rune() == 'p' && !g.Over && !*tutorial:
					paused = !paused
				case ev.Rune() == 'r' && g.Over:
					g = game.New(*size, rng)
					dp.Reset()
				}
			}
		case now := <-poll.C:
			// The poll only matters when it releases a pending turn; don't
			// repaint 50 times a second for nothing.
			a, ok := dp.Flush(now)
			changed = ok
			if ok && !g.Over && !paused {
				g.Apply(a)
			}
		case <-stepC:
			// Checked before stepping, so the tick that ends the game
			// still repaints to show the game-over screen.
			if paused || g.Over {
				changed = false
			} else {
				g.Step()
			}
		}
		if changed {
			paint()
		}
	}
}

func arrow(k tcell.Key) (game.Dir, bool) {
	switch k {
	case tcell.KeyUp:
		return game.Up, true
	case tcell.KeyDown:
		return game.Down, true
	case tcell.KeyLeft:
		return game.Left, true
	case tcell.KeyRight:
		return game.Right, true
	}
	return 0, false
}

func show(scr tcell.Screen, g *game.Game, mode string, tutorial, paused bool, board []string) {
	scr.Clear()
	base := tcell.StyleDefault
	put := func(row int, s string, st tcell.Style) {
		col := 0
		for _, ch := range s {
			cs := st
			switch ch {
			case render.Head:
				cs = base.Foreground(tcell.ColorLime).Bold(true)
			case render.Body:
				cs = base.Foreground(tcell.ColorGreen)
			case render.Food:
				cs = base.Foreground(tcell.ColorRed).Bold(true)
			case render.Empty, '-', '|', '/', '+':
				cs = base.Foreground(tcell.ColorGray)
			}
			scr.SetContent(col, row, ch, nil, cs)
			col++
		}
	}
	put(0, fmt.Sprintf("snake3d   score %d   length %d   view %s", g.Score, len(g.Snake), mode), base.Bold(true))
	put(1, "axes: "+g.Legend(), base)
	for i, line := range board {
		put(3+i, line, base)
	}
	row := 4 + len(board)
	switch {
	case g.Won:
		put(row, "You filled the cube! r restart, q quit", base.Bold(true))
	case g.Over:
		put(row, "Game over. r restart, q quit", base.Foreground(tcell.ColorRed).Bold(true))
	case paused:
		put(row, "Paused. p resume", base.Bold(true))
	case tutorial:
		put(row, "space step · arrows turn · double-tap arrow rotates world · q quit", base)
	default:
		put(row, "arrows turn · double-tap arrow rotates world · p pause · q quit", base)
	}
	scr.Show()
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "snake3d:", msg)
	os.Exit(2)
}
