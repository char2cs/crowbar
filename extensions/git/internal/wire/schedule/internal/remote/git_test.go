package remote_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	remote "github.com/char2cs/crowbar/extensions/git/internal/schedule/remote"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
)

type scriptedRunner struct {
	result   cli.Result
	failure  error
	requests []cli.Request
}

func (r *scriptedRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	r.requests = append(r.requests, req)
	return r.result, r.failure
}

func TestGitFetchUpdatesTheBranchWithTheFetchTimeout(t *testing.T) {
	runner := &scriptedRunner{}
	if err := wire.NewDeps(wire.Ports{Runner: runner}).Git.Fetch("/wt", "feat"); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	got := runner.requests[0]
	requireEqual(t, [3]string{got.Template, got.Cwd, strings.Join(got.Args, " ")}, [3]string{"git", "/wt", "fetch origin feat"})
	requireEqual(t, got.Timeout, 3*time.Minute)
}

type fetchFailure struct {
	name   string
	runner *scriptedRunner
}

func (tc fetchFailure) run() func(t *testing.T) {
	return func(t *testing.T) {
		if err := wire.NewDeps(wire.Ports{Runner: tc.runner}).Git.Fetch("/wt", "feat"); err == nil {
			t.Fatal("Fetch succeeded")
		}
	}
}

func TestGitReportsAFailedFetchOrRun(t *testing.T) {
	cases := []fetchFailure{
		{"exit status", &scriptedRunner{result: cli.Result{ExitCode: 128, Stderr: "no remote"}}},
		{"run failure", &scriptedRunner{failure: errors.New("boom")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

func TestGitFastForwardMergesOnlyFastForwards(t *testing.T) {
	runner := &scriptedRunner{}
	if err := wire.NewDeps(wire.Ports{Runner: runner}).Git.FastForward("/wt", "origin/main"); err != nil {
		t.Fatalf("FastForward: %v", err)
	}
	requireEqual(t, strings.Join(runner.requests[0].Args, " "), "merge --ff-only origin/main")
}

type dirtyCase struct {
	name      string
	result    cli.Result
	wantDirty bool
}

func (tc dirtyCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		err := wire.NewDeps(wire.Ports{Runner: &scriptedRunner{result: tc.result}}).Git.FastForward("/wt", "origin/main")
		var dirty remote.DirtyTreeError
		requireEqual(t, errors.As(err, &dirty), tc.wantDirty)
		requireEqual(t, err != nil, true)
	}
}

func TestGitFastForwardNamesADirtyTree(t *testing.T) {
	cases := []dirtyCase{
		{"local changes", cli.Result{ExitCode: 1, Stderr: "error: Your local changes would be overwritten"}, true},
		{"commit or stash", cli.Result{ExitCode: 128, Stderr: "Please commit or stash them."}, true},
		{"diverged", cli.Result{ExitCode: 128, Stderr: "fatal: Not possible to fast-forward, aborting."}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

func requireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
