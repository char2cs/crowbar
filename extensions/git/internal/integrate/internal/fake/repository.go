package fake

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

func (w *World) Script(
	dir string,
	stdout string,
	args ...string,
) {
	w.scripts[dir+" "+strings.Join(args, " ")] = cli.Result{Stdout: stdout}
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if err = w.faults["git"]; err != nil {
		return cli.Result{}, err
	}
	scripted, found := w.scripts[dir+" "+strings.Join(args, " ")]
	if !found {
		return cli.Result{ExitCode: 1, Stderr: "unscripted"}, nil
	}
	return scripted, nil
}

func (w *World) Merge(req plan.Request) (
	outcome plan.Outcome,
	err error,
) {
	w.merges = append(w.merges, req)
	return w.outcome, w.faults["merge"]
}

func (w *World) Merges() []plan.Request {
	return w.merges
}

func (w *World) Reparent(req move.ReparentRequest) (
	outcome plan.Outcome,
	err error,
) {
	w.reparents = append(w.reparents, req)
	return w.outcome, w.faults["reparent"]
}

func (w *World) Reparents() []move.ReparentRequest {
	return w.reparents
}

func (w *World) Commit(req save.CommitRequest) error {
	w.commits = append(w.commits, req)
	return w.faults["commit"]
}

func (w *World) Commits() []save.CommitRequest {
	return w.commits
}

func (w *World) LeaveAsFound(dir string) error {
	w.restored = append(w.restored, dir)
	return w.faults["restore:"+dir]
}

func (w *World) Restored() []string {
	return w.restored
}

func (w *World) Strategy(string) (
	strategy scope.Strategy,
	err error,
) {
	return w.chosen, w.faults["strategy"]
}

func (w *World) SetStrategy(
	owner string,
	strategy scope.Strategy,
) error {
	w.stored = append(w.stored, owner+"="+string(strategy))
	return w.faults["set-strategy"]
}

func (w *World) Stored() []string {
	return w.stored
}

func (w *World) Refresh(
	_ string,
	key string,
) error {
	w.refreshed = append(w.refreshed, key)
	return w.faults["refresh"]
}

func (w *World) Refreshed() []string {
	return w.refreshed
}

func (w *World) Unscript(
	dir string,
	args ...string,
) {
	delete(w.scripts, dir+" "+strings.Join(args, " "))
}
