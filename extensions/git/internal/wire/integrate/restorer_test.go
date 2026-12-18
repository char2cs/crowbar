package integrate_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/integrate"
)

type scriptedGit struct {
	gitDir   cli.Result
	abort    cli.Result
	failure  error
	commands []string
}

func (g *scriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	g.commands = append(g.commands, strings.Join(args, " "))
	if g.failure != nil {
		return cli.Result{}, g.failure
	}
	if args[0] == "rev-parse" {
		return g.gitDir, nil
	}
	return g.abort, nil
}

type markerFiles struct {
	present []string
}

func (f markerFiles) Stat(path string) (
	entry file.Entry,
	err error,
) {
	if slices.Contains(f.present, path) {
		return file.Entry{}, nil
	}
	return file.Entry{}, errors.New("missing")
}

func TestRestorerAbortsWhatWasLeftInProgress(t *testing.T) {
	cases := []struct {
		name    string
		gitDir  cli.Result
		present []string
		abort   cli.Result
		failure error
		want    []string
		wantErr bool
	}{
		{"nothing in progress", cli.Result{Stdout: ".git\n"}, nil, cli.Result{}, nil, []string{"rev-parse --git-dir"}, false},
		{"rebase", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/rebase-merge"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "rebase --abort"}, false},
		{"applying rebase", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/rebase-apply"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "rebase --abort"}, false},
		{"squash", cli.Result{Stdout: "/main/.git/worktrees/wt\n"}, []string{"/main/.git/worktrees/wt/SQUASH_HEAD"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "reset --merge"}, false},
		{"merge", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/MERGE_HEAD"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "merge --abort"}, false},
		{"squash message", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/SQUASH_MSG"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "reset --merge"}, false},
		{"git dir unknown", cli.Result{ExitCode: 128}, []string{"/wt/.git/MERGE_HEAD"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "merge --abort"}, false},
		{"abort refused", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/MERGE_HEAD"}, cli.Result{ExitCode: 1, Stderr: "no"}, nil, []string{"rev-parse --git-dir", "merge --abort"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			git := &scriptedGit{gitDir: tc.gitDir, abort: tc.abort, failure: tc.failure}
			deps := wire.NewDeps(wire.Ports{Git: git, Files: markerFiles{present: tc.present}})
			err := deps.Restorer.LeaveAsFound(filepath.Join("/wt"))
			requireEqual(t, err != nil, tc.wantErr)
			requireEqual(t, strings.Join(git.commands, ";"), strings.Join(tc.want, ";"))
		})
	}
}

func TestRestorerReportsAGitFailure(t *testing.T) {
	git := &scriptedGit{failure: errors.New("boom"), gitDir: cli.Result{}}
	deps := wire.NewDeps(wire.Ports{Git: git, Files: markerFiles{present: []string{"/wt/.git/MERGE_HEAD"}}})
	if err := deps.Restorer.LeaveAsFound("/wt"); err == nil {
		t.Fatal("LeaveAsFound ignored a git failure")
	}
}

func TestRestorerAbortsARealConflictedMerge(t *testing.T) {
	r := newRig(t)
	r.repo.Git("checkout", "-q", "-b", "other")
	r.repo.Write("a.txt", "other\n")
	r.repo.Git("commit", "-aqm", "other")
	r.repo.Git("checkout", "-q", mainBranch)
	r.repo.Write("a.txt", "main\n")
	r.repo.Git("commit", "-aqm", "main")
	if result, err := r.git.Run(r.repo.Dir(), "merge", "other"); err != nil || result.ExitCode == 0 {
		t.Fatalf("merge = %+v, %v, want a conflict", result, err)
	}
	if err := r.deps().Restorer.LeaveAsFound(r.repo.Dir()); err != nil {
		t.Fatalf("LeaveAsFound: %v", err)
	}
	requireEqual(t, r.repo.Git("status", "--porcelain"), "")
	if err := r.deps().Restorer.LeaveAsFound(r.repo.Dir()); err != nil {
		t.Fatalf("LeaveAsFound on a clean checkout: %v", err)
	}
}
