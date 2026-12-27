package integration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

const ErrBoom = fault("boom")

type fault string

func (f fault) Error() string {
	return string(f)
}

type World struct {
	folders   []kind.Folder
	live      map[string]bool
	scripts   map[string]cli.Result
	faults    map[string]error
	operation *operationRecord
	states    []string
	moves     []string
	marks     []string
	merges    []plan.Request
	reparents []move.ReparentRequest
	stages    []string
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

func (w *World) Fail(
	name string,
	err error,
) {
	w.faults[name] = err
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

func (w *World) Service() integrate.Integrator {
	return integrate.New(w.Deps())
}

func (w *World) Warn(message string) {
	w.warns = append(w.warns, message)
}

func Fault(name string) func(*World) {
	return func(w *World) {
		w.faults[name] = ErrBoom
	}
}

func (fed *World) Feed(
	dir string,
	_ []byte,
	args ...string,
) (
	cli.Result,
	error,
) {
	return fed.Run(dir, args...)
}
