package fake

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

var ErrBoom = errors.New("boom")

type World struct {
	folders   []kind.Folder
	live      map[string]bool
	scripts   map[string]cli.Result
	faults    map[string]error
	operation *operationRecord
	states    []string
	moves     []string
	merges    []plan.Request
	reparents []move.ReparentRequest
	commits   []save.CommitRequest
	restored  []string
	refreshed []string
	chosen    scope.Strategy
	stored    []string
	warns     []string
	outcome   plan.Outcome
	started   int
}

func NewWorld() *World {
	return &World{
		folders: tree(),
		live:    map[string]bool{},
		scripts: map[string]cli.Result{},
		faults:  map[string]error{},
		chosen:  scope.StrategySquash,
	}
}

func Fault(name string) func(*World) {
	return func(w *World) {
		w.faults[name] = ErrBoom
	}
}

func (w *World) Fail(
	name string,
	err error,
) {
	w.faults[name] = err
}

func (w *World) MarkRunning(
	running ...string,
) {
	for _, folder := range running {
		w.live[folder] = true
	}
}

func (w *World) SetOutcome(outcome plan.Outcome) {
	w.outcome = outcome
}

func (w *World) SetChosen(chosen scope.Strategy) {
	w.chosen = chosen
}

func (w *World) Deps() lifecycle.Deps {
	return lifecycle.Deps{
		Folders:    w,
		Threads:    w,
		Operations: w,
		Merging:    w,
		Restorer:   w,
		Strategies: w,
		Refresher:  w,
		Git:        w,
		Logger:     w,
	}
}

func (w *World) Service() *integrate.Service {
	return integrate.New(w.Deps())
}

func (w *World) Committer() *commit.Committer {
	return commit.New(lifecycle.NewSession(w.Deps()))
}

func (w *World) Retrier() *retry.Retrier {
	return retry.New(lifecycle.NewSession(w.Deps()))
}

func (w *World) Strategist() *strategy.Strategist {
	return strategy.New(lifecycle.NewSession(w.Deps()))
}

func (w *World) Warn(message string) {
	w.warns = append(w.warns, message)
}

func (w *World) Warns() []string {
	return w.warns
}

func (w *World) DidWork() bool {
	if w.started != 0 {
		return true
	}
	if len(w.states) != 0 {
		return true
	}
	return len(w.merges)+len(w.reparents)+len(w.moves) != 0
}

func (w *World) Heal(name string) {
	delete(w.faults, name)
}
