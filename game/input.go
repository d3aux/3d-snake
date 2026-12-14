package game

import "time"

type ActionKind int

const (
	TurnAction ActionKind = iota
	RotateAction
)

// Action is what an arrow press resolves to.
type Action struct {
	Kind ActionKind
	Dir  Dir
}

// Apply performs the action on the game.
func (g *Game) Apply(a Action) {
	if a.Kind == RotateAction {
		g.Rotate(a.Dir)
	} else {
		g.Turn(a.Dir)
	}
}

// DoublePress tells single arrow presses (turn) apart from double
// presses of the same arrow (rotate). A single press is held until
// Window has passed without a matching second press.
type DoublePress struct {
	Window time.Duration

	pending bool
	key     Dir
	at      time.Time
}

// Press records an arrow press and returns any actions it resolves.
func (d *DoublePress) Press(k Dir, now time.Time) []Action {
	var out []Action
	if d.pending {
		if d.key == k && now.Sub(d.at) <= d.Window {
			d.pending = false
			return []Action{{RotateAction, k}}
		}
		// A different key (or a late repeat) settles the earlier press.
		out = append(out, Action{TurnAction, d.key})
	}
	d.pending, d.key, d.at = true, k, now
	return out
}

// Flush releases a pending press as a turn once its window has expired.
func (d *DoublePress) Flush(now time.Time) (Action, bool) {
	if d.pending && now.Sub(d.at) > d.Window {
		d.pending = false
		return Action{TurnAction, d.key}, true
	}
	return Action{}, false
}

// Settle releases a pending press as a turn immediately, without waiting
// for the window. Used when the player commits to a move (tutorial step).
func (d *DoublePress) Settle() (Action, bool) {
	if d.pending {
		d.pending = false
		return Action{TurnAction, d.key}, true
	}
	return Action{}, false
}

// Reset drops any pending press.
func (d *DoublePress) Reset() { d.pending = false }
