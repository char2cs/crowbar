package branchout_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

func TestCutThroughTheWiredDepsMakesTheBranchInANewWorktree(t *testing.T) {
	r := rig.New(t)
	key, path := r.Queue()
	if _, err := branchout.New(r.Deps()).Cut(r.Call(), rig.CutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	rig.RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat")
	started := r.Host.Operations.Started()
	rig.RequireEqual(t, len(started), 1)
	outcome, finished := started[0].Result()
	rig.RequireEqual(t, finished && outcome.Succeeded, true)
	rig.RequireEqual(t, *started[0].Folder(), key)
}

func TestCutThroughTheWiredDepsFailsTheOperationWhenTheBranchExists(t *testing.T) {
	r := rig.New(t)
	_, path := r.Queue()
	r.Repo.Git("branch", "feat")
	_, err := branchout.New(r.Deps()).Cut(r.Call(), rig.CutValues)
	var failure problem.Error
	if !errors.As(err, &failure) || failure.Kind != problem.KindFailed {
		t.Fatalf("err = %v, want a failed guest error", err)
	}
	outcome, finished := r.Host.Operations.Started()[0].Result()
	rig.RequireEqual(t, finished && !outcome.Succeeded, true)
	if got := r.Notices.ByThread[rig.ThreadID]; !strings.Contains(got.Text, "feat") {
		t.Fatalf("notice = %+v", got)
	}
	rig.RequireEqual(t, strings.Contains(r.Repo.Git("worktree", "list"), path), false)
}
