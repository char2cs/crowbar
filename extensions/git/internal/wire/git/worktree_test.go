package git_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type resultCase struct {
	name   string
	runner *scriptedRunner
	want   worktree.Result
	failed bool
}

func (tc resultCase) run(t *testing.T) {
	got, err := wire.NewWorktree(tc.runner).Run(worktree.Request{Cwd: "/repo"})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, failed want %v", err, tc.failed)
	}
	if got != tc.want {
		t.Fatalf("result = %+v, want %+v", got, tc.want)
	}
}

func TestWorktreeRunMapsResult(t *testing.T) {
	cases := []resultCase{
		{
			name:   "result shape",
			runner: &scriptedRunner{result: cli.Result{Stdout: "o", Stderr: "e", ExitCode: 2}},
			want:   worktree.Result{Stdout: "o", Stderr: "e", ExitCode: 2},
		},
		{
			name:   "failure",
			runner: &scriptedRunner{result: cli.Result{ExitCode: 1}, failure: errors.New("boom")},
			failed: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorktreeRunPassesRequestToTheGitTemplate(t *testing.T) {
	runner := &scriptedRunner{}
	req := worktree.Request{Cwd: "/repo", Args: []string{"worktree", "list"}, Timeout: time.Minute}
	if _, err := wire.NewWorktree(runner).Run(req); err != nil {
		t.Fatalf("run: %v", err)
	}
	want := cli.Request{Template: cli.TemplateGit, Cwd: "/repo", Args: req.Args, Timeout: time.Minute}
	if !reflect.DeepEqual(runner.requests[0], want) {
		t.Fatalf("request = %+v, want %+v", runner.requests[0], want)
	}
}

func TestWorktreeServiceRunsOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	service := worktree.New(wire.NewWorktree(newRunner(repo)), nopLogger{}, worktree.Roots(func() []string { return nil }))
	entries, err := service.List(repo.Dir())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %+v, want the main worktree", entries)
	}
}

type nopLogger struct{}

func (nopLogger) Warn(string) {}
