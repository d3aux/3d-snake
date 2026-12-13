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

func main() {
	flat := flag.Bool("flat", false, "flat orthographic view, no depth cue (default)")
	iso := flag.Bool("isometric", false, "oblique pseudo-3D view of the cube")
	size := flag.Int("size", 8, "cube edge length (4-16)")
	speed := flag.Int("speed", 300, "milliseconds per snake step")
	seed := flag.Uint64("seed", 0, "random seed for food placement (0 = random)")
	window := flag.Int("double", 250, "double-press window in milliseconds")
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

	step := time.NewTicker(time.Duration(*speed) * time.Millisecond)
	defer step.Stop()
	poll := time.NewTicker(20 * time.Millisecond)
	defer poll.Stop()

	paint := func() { show(scr, g, mode, paused, draw(g)) }
	paint()
	for {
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
				case ev.Rune() == 'p' && !g.Over:
					paused = !paused
				case ev.Rune() == 'r' && g.Over:
					g = game.New(*size, rng)
					dp.Reset()
				}
			}
		case now := <-poll.C:
			if a, ok := dp.Flush(now); ok && !g.Over && !paused {
				g.Apply(a)
			}
		case <-step.C:
			if !paused {
				g.Step()
			}
		}
		paint()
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

func show(scr tcell.Screen, g *game.Game, mode string, paused bool, board []string) {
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
	default:
		put(row, "arrows turn · double-tap arrow rotates world · p pause · q quit", base)
	}
	scr.Show()
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "snake3d:", msg)
	os.Exit(2)
}
