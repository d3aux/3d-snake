![
   __       __      ____                           __
 /'__`\    /\ \    /\  _`\                        /\ \
/\_\L\ \   \_\ \   \ \,\L\_\     ___       __     \ \ \/'\       __
\/_/_\_<_  /'_` \   \/_\__ \   /' _ `\   /'__`\    \ \ , <     /'__`\
  /\ \L\ \/\ \L\ \    /\ \L\ \ /\ \/\ \ /\ \L\.\_   \ \ \\`\  /\  __/
  \ \____/\ \___,_\   \ `\____\\ \_\ \_\\ \__/.\_\   \ \_\ \_\\ \____\
   \/___/  \/__,_ /    \/_____/ \/_/\/_/ \/__/\/_/    \/_/\/_/ \/____/

                   ~ pong for the new millennium ~
                    ~ SNAKE GAME IN 3 DIMENSIONS ~
](https://github.com/d3aux/3d-snake/blob/main/LogoNoGridlines.png)

The classic game of Snake is better than even Tetris for zoning out to, but ever wanted it to be even harder?

Free your snake to live in 3 dimensions. You play as the snake, moving across the grid with classic up-down-left-right arrow key controls. Double-tap your arrow key to move the gameplay screen around the origin.

The default view is the hardest: you see only the 2 dimensional axis under present consideration.

The isometric view gives you a sense of depth; see where along the z axis you might find your dinner.

3d snake is hard, so tutorial mode might help you get the hang of it: move the snake forward at your own speed by pressing the spacebar, so you can get used to the controls.

## Run

3d snake is at present a CLI game written in Golang, so download the repository and build from root to try it out. You can then run the executable from your command line.

```sh
go build -o snake3d ./cmd/snake3d
./snake3d                    # flat view (default)
./snake3d --isometric        # oblique wireframe view of the cube
./snake3d --tutorial         # step mode: the snake moves only when you press space
./snake3d --help             # all gameplays, controls and flags
```

## Gameplays

3d Snake offers the player several modifications to gameplay. You can choose the view of the game and the pace of the snake's progression.

**Views**

- `--flat` (default): looks straight down one axis. Depth is hidden entirely; when the snake and food overlap on screen, the nearer one is drawn. Rotate the world to find the (x, y, z) coordinate.
- `--isometric`: draws the cube as a wireframe at an angle so all three axes are partly visible. You get a sense of depth, but the coordinate information is less precise.

**Pace**

- Real time (default 20ms): the snake moves one cell every `--speed` milliseconds. Speed up or slow down the snake with the --speed flag.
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

