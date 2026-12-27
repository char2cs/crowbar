package integration

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

func (w *World) SetOutcome(outcome plan.Outcome) {
	w.outcome = outcome
}

func (w *World) SetChosen(chosen scope.Strategy) {
	w.chosen = chosen
}

func (w *World) States() []string {
	return w.states
}

func (w *World) Merges() []plan.Request {
	return w.merges
}

func (w *World) Stages() []string {
	return w.stages
}

func (w *World) Commits() []save.CommitRequest {
	return w.commits
}

func (w *World) Warns() []string {
	return w.warns
}

func (w *World) Reparents() []move.ReparentRequest {
	return w.reparents
}

func (w *World) Restored() []string {
	return w.restored
}

func (w *World) Refreshed() []string {
	return w.refreshed
}

func (w *World) Stored() []string {
	return w.stored
}

func (w *World) Heal(name string) {
	delete(w.faults, name)
}

func (w *World) Marks() []string {
	return w.marks
}

func (w *World) Moves() []string {
	return w.moves
}
