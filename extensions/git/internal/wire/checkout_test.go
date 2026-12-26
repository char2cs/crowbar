package wire_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

type resultCase struct {
	name   string
	runner *scriptedRunner
	want   port.Result
	failed bool
}

func (tc resultCase) run(t *testing.T) {
	got, err := wire.NewWorktree(tc.runner).Run(port.Request{Cwd: "/repo"})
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
			want:   port.Result{Stdout: "o", Stderr: "e", ExitCode: 2},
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
	req := port.Request{Cwd: "/repo", Args: []string{"worktree", "list"}, Timeout: time.Minute}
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
	runner := wire.NewWorktree(newWorld(repo).runner)
	allocated := filepath.Join(t.TempDir(), "spaces", "s1", "git")
	space := spaces{roots: map[string][]string{"s1": {allocated}}}
	call := invocation.Call{SpaceID: "s1"}
	log := &warnings{}
	current := func() invocation.Call { return call }
	path := filepath.Join(allocated, "feat.1")
	owned := wire.NewOwnership(current, ownedBySpace{paths: map[string][]string{"s1": {path}}})
	service := worktree.New(runner, log, wire.NewRoots(current, space), owned, fake.DiskPaths{})

	if _, err := service.Create(repo.Dir(), path, "feat", checkout.Parent{Branch: "main"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	holder, err := service.ResolveHolder(repo.Dir(), "feat")
	managed := holder.Kind == checkout.HeldByManaged && holder.Path == path
	if err != nil || !managed {
		t.Fatalf("holder = %+v err=%v", holder, err)
	}

	call.SpaceID = "s2"
	holder, err = service.ResolveHolder(repo.Dir(), "feat")
	if err != nil || holder.Kind != checkout.HeldByExternal {
		t.Fatalf("holder in another space = %+v err=%v", holder, err)
	}

	call.SpaceID = "s1"
	service.Remove(repo.Dir(), path)
	entries, err := service.List(repo.Dir())
	removed := len(entries) == 1 && len(log.messages) == 0
	if err != nil || !removed {
		t.Fatalf("entries = %+v err=%v warnings=%v", entries, err, log.messages)
	}
}
