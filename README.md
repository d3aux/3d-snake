# snake3d

PONG FOR THE NEW MILLENIUM!

SNAKE GAME IN 3 DIMENSIONS!

The classic game of Snake is better than even Tetris for zoning out to, but ever wanted it to be even harder?

The snake and the food each have an (x, y, z) position, and you only eat when the head reaches the food's exact cell. The screen shows two axes at a time, so you have to rotate the world around you to see the third. Single-tap arrow key to move the snake, and double-tap arrow key to rotate the world around the snake.

## Run

```sh
go build -o snake3d ./cmd/snake3d
./snake3d                    # flat view (default)
./snake3d --isometric        # oblique wireframe view of the cube
```

Flags: `--flat` | `--isometric`, `--size 4..16` (default 8), `--speed` ms per step (default 300), `--double` double-tap window in ms (default 250), `--seed` for repeatable food.

## Controls

| Key | Action |
| --- | --- |
| arrow (single tap) | turn the snake toward that on-screen direction |
| arrow (double tap) | rotate the world 90°: ←/→ about the vertical screen axis, ↑/↓ about the horizontal one |
| `p` | pause |
| `r` | restart after game over |
| `q` / Esc | quit |

A single tap waits for the double-tap window before turning, so turns land about 250 ms after the key press. The `axes:` line shows which world axis currently points right, up and into the screen.

Hitting any wall of the cube or your own body ends the game.

## Layout

- `game/`: rules, rotation maths and double-tap detection.
- `render/`: text renderers for the flat and isometric views.
- `cmd/snake3d/`: terminal frontend (tcell).

