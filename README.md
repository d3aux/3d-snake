# snake3d

```text
   __       __      ____                           __
 /'__`\    /\ \    /\  _`\                        /\ \
/\_\L\ \   \_\ \   \ \,\L\_\     ___       __     \ \ \/'\       __
\/_/_\_<_  /'_` \   \/_\__ \   /' _ `\   /'__`\    \ \ , <     /'__`\
  /\ \L\ \/\ \L\ \    /\ \L\ \ /\ \/\ \ /\ \L\.\_   \ \ \\`\  /\  __/
  \ \____/\ \___,_\   \ `\____\\ \_\ \_\\ \__/.\_\   \ \_\ \_\\ \____\
   \/___/  \/__,_ /    \/_____/ \/_/\/_/ \/__/\/_/    \/_/\/_/ \/____/

                   ~ pong for the new millennium ~
                    ~ SNAKE GAME IN 3 DIMENSIONS ~
```

The classic game of Snake is better than even Tetris for zoning out to, but ever wanted it to be even harder?

The snake and the food each have an (x, y, z) position, and you only eat when the head reaches the food's exact cell. The screen shows two axes at a time, so you have to rotate the world around you to see the third. Single-tap arrow key to move the snake, and double-tap arrow key to rotate the world around the snake.

## Run

```sh
go build -o snake3d ./cmd/snake3d
./snake3d                    # flat view (default)
./snake3d --isometric        # oblique wireframe view of the cube
./snake3d --tutorial         # step mode: the snake moves only when you press space
./snake3d --help             # all gameplays, controls and flags
```

## Gameplays

A gameplay is a view combined with a pace. Pick one view, then add `--tutorial` if you want step mode.

**Views**

- `--flat` (default): looks straight down one axis. Depth is hidden entirely; when two things overlap on screen, the nearer one is drawn. Rotate to find the missing coordinate.
- `--isometric`: draws the cube as a wireframe at an angle so all three axes are partly visible. Easier to read, though some positions can still look alike.

**Pace**

- Real time (default): the snake moves one cell every `--speed` milliseconds.
- `--tutorial`: step mode. The snake moves only when you press space, so you can rotate, look and plan each move. A good way to learn how rotation and turning work before playing in real time.

For example, `./snake3d --isometric --tutorial` is the gentlest start and `./snake3d --flat` is the hardest.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--flat` / `--isometric` | flat | view (choose one) |
| `--tutorial` | off | step mode: move only on space |
| `--size` | 8 | cube edge length, 4–16 |
| `--speed` | 300 | milliseconds per step (ignored with `--tutorial`) |
| `--double` | 250 | double-tap window in milliseconds |
| `--seed` | random | seed for repeatable food placement |

## Controls

| Key | Action |
| --- | --- |
| arrow (single tap) | turn the snake toward that on-screen direction |
| arrow (double tap) | rotate the world 90°: ←/→ about the vertical screen axis, ↑/↓ about the horizontal one |
| space | move one step (`--tutorial` only) |
| `p` | pause (real time only) |
| `r` | restart after game over |
| `q` / Esc | quit |

A single tap waits for the double-tap window before turning, so turns land about 250 ms after the key press. In `--tutorial`, pressing space applies a waiting turn immediately before stepping. The `axes:` line shows which world axis currently points right, up and into the screen.

Hitting any wall of the cube or your own body ends the game.

## Layout

- `game/`: rules, rotation maths and double-tap detection.
- `render/`: text renderers for the flat and isometric views.
- `cmd/snake3d/`: terminal frontend (tcell).

