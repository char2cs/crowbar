package integration

import (
	"io"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

func (w *World) DidWork() bool {
	if w.started != 0 {
		return true
	}
	if len(w.states) != 0 {
		return true
	}
	return len(w.merges)+len(w.reparents)+len(w.moves) != 0
}

func (w *World) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = w.Run(dir, args...)
	return gitport.Replay(out, result, err)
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
	if args[0] == "update-ref" {
		w.marks = append(w.marks, dir+" "+strings.Join(args[1:], " "))
		return cli.Result{}, w.faults["update-ref"]
	}
	if strings.Join(args, " ") == "rev-parse --verify --quiet HEAD" {
		return w.head(), w.faults["rev-parse"]
	}
	scripted, found := w.scripts[dir+" "+strings.Join(args, " ")]
	if !found && args[0] == "symbolic-ref" {
		return w.headOf(dir), nil
	}
	if !found && args[0] == "merge-tree" {
		return cli.Result{Stdout: "tree\n"}, nil
	}
	if !found {
		return cli.Result{ExitCode: 1, Stderr: "unscripted"}, nil
	}
	return scripted, nil
}

func (w *World) headOf(dir string) cli.Result {
	index := slices.IndexFunc(w.folders, func(folder kind.Folder) bool {
		return folder.Path == dir && folder.Branch != ""
	})
	if index < 0 {
		return cli.Result{ExitCode: 1}
	}
	return cli.Result{Stdout: w.folders[index].Branch + "\n"}
}

func (w *World) Clash(
	dir string,
	base string,
) {
	w.scripts[dir+" cherry "+base+" HEAD"] = cli.Result{}
	w.scripts[dir+" merge-tree --write-tree "+base+" HEAD"] = cli.Result{Stdout: "tree\n", ExitCode: 1}
}

func (w *World) Merge(req plan.Request) (
	outcome plan.Outcome,
	err error,
) {
	w.merges = append(w.merges, req)
	return w.outcome, w.faults["merge"]
}

func (w *World) Reparent(req move.ReparentRequest) (
	outcome plan.Outcome,
	err error,
) {
	w.reparents = append(w.reparents, req)
	return w.outcome, w.faults["reparent"]
}

func (w *World) Stage(
	dir string,
	chosen []string,
	leaving []string,
) error {
	stage := dir + " " + strings.Join(chosen, " ")
	if len(leaving) > 0 {
		stage += " without " + strings.Join(leaving, " ")
	}
	w.stages = append(w.stages, stage)
	return w.faults["stage"]
}

func (w *World) Commit(req save.CommitRequest) error {
	w.commits = append(w.commits, req)
	return w.faults["commit"]
}

func (w *World) LeaveAsFound(dir string) error {
	w.restored = append(w.restored, dir)
	return w.faults["restore:"+dir]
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

func (w *World) Script(
	dir string,
	stdout string,
	args ...string,
) {
	w.scripts[dir+" "+strings.Join(args, " ")] = cli.Result{Stdout: stdout}
}

func (w *World) Unscript(
	dir string,
	args ...string,
) {
	delete(w.scripts, dir+" "+strings.Join(args, " "))
}

func (w *World) head() cli.Result {
	if len(w.merges) == 0 {
		return cli.Result{Stdout: "before-merge\n"}
	}
	return cli.Result{Stdout: "after-merge\n"}
}
