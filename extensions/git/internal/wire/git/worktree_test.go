package git_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestWorktreeRunMapsRequestAndResult(t *testing.T) {
	cases := []struct {
		name    string
		runner  *scriptedRunner
		want    worktree.Result
		wantErr error
	}{
		{
			name:   "result shape",
			runner: &scriptedRunner{result: cli.Result{Stdout: "o", Stderr: "e", ExitCode: 2}},
			want:   worktree.Result{Stdout: "o", Stderr: "e", ExitCode: 2},
		},
		{
			name:    "failure",
			runner:  &scriptedRunner{result: cli.Result{ExitCode: 1}, failure: errors.New("boom")},
			wantErr: errors.New("boom"),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := wire.NewWorktree(tc.runner).Run(worktree.Request{Cwd: "/repo", Args: []string{"worktree", "list"}, Timeout: time.Minute})
			if (err == nil) != (tc.wantErr == nil) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("result = %+v, want %+v", got, tc.want)
			}
			req := tc.runner.requests[0]
			if req.Template != cli.TemplateGit || req.Cwd != "/repo" || req.Timeout != time.Minute || len(req.Args) != 2 {
				t.Fatalf("request = %+v", req)
			}
		})
	}
}

func TestWorktreeServiceRunsOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	service := worktree.New(wire.NewWorktree(newRunner(repo)), nopLogger{}, nil)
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
