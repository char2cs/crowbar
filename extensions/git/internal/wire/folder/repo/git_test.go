package repo_test

import (
	"errors"
	"reflect"
	"testing"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	domainfailure "github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	domainrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
)

type runner struct {
	result  cli.Result
	failure error
	dirs    []string
	args    [][]string
}

func (r *runner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	r.dirs = append(r.dirs, dir)
	r.args = append(r.args, args)
	return r.result, r.failure
}

type lister struct {
	entries []checkout.Entry
	failure error
}

func (l lister) List(dir string) (
	entries []checkout.Entry,
	err error,
) {
	return l.entries, l.failure
}

type verifyCase struct {
	name string
	run  *runner
	want error
}

func (tc verifyCase) check(t *testing.T) {
	err := repo.NewGit(tc.run, lister{}).Verify("/r")
	if !errors.Is(err, tc.want) {
		t.Fatalf("err = %v, want %v", err, tc.want)
	}
	want := [][]string{{"rev-parse", "--git-dir"}}
	if !reflect.DeepEqual(tc.run.args, want) || tc.run.dirs[0] != "/r" {
		t.Fatalf("ran %v in %v", tc.run.args, tc.run.dirs)
	}
}

func TestGitVerifyClassifiesTheOutcome(t *testing.T) {
	boom := errors.New("boom")
	cases := []verifyCase{
		{"repository", &runner{}, nil},
		{"not a repository", &runner{result: cli.Result{ExitCode: 128}}, domainfailure.NotRepositoryError{Dir: "/r"}},
		{"process denied", &runner{failure: denied(problem.KindNeedsApproval)}, domainfailure.DeniedError{Op: "process"}},
		{"other failure", &runner{failure: boom}, boom},
		{"folder gone", &runner{failure: problem.Error{Kind: problem.KindNotFound}}, domainfailure.NotRepositoryError{Dir: "/r"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type worktreesCase struct {
	name    string
	failure error
	want    error
}

func (tc worktreesCase) run(t *testing.T) {
	_, err := repo.NewGit(&runner{}, lister{failure: tc.failure}).Worktrees("/r")
	if !errors.Is(err, tc.want) {
		t.Fatalf("err = %v, want %v", err, tc.want)
	}
}

func TestGitWorktreesListsPathAndBranch(t *testing.T) {
	entries := []checkout.Entry{{Path: "/r", Branch: "main", Head: "abc"}, {Path: "/w", Branch: "feat", Prunable: true}, {Path: "/k", Locked: true}}
	got, err := repo.NewGit(&runner{}, lister{entries: entries}).Worktrees("/r")
	want := []domainrepo.Worktree{{Path: "/r", Branch: "main", Head: "abc"}, {Path: "/w", Branch: "feat", Prunable: true}, {Path: "/k", Locked: true}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v err=%v, want %+v", got, err, want)
	}
}

func TestGitWorktreesClassifyFailures(t *testing.T) {
	boom := errors.New("boom")
	cases := []worktreesCase{
		{"denied", denied(problem.KindNeedsApproval), domainfailure.DeniedError{Op: "process"}},
		{"other", boom, boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func denied(kind problem.ErrorKind) error {
	return problem.Error{Kind: kind, Message: "no"}
}
