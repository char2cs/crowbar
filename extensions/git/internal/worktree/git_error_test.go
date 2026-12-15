package worktree_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type gitErrorCase struct {
	name   string
	result worktree.Result
	want   string
}

func (c gitErrorCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return c.result
	}}
	err := worktree.New(runner, &recorder{}, noRoots).Prune("/repo")
	gitErr := requireAs[*worktree.GitError](t, err)
	requireEqual(t, gitErr.ExitCode, c.result.ExitCode)
	requireEqual(t, err.Error(), c.want)
}

func TestGitErrorMessage(t *testing.T) {
	cases := []gitErrorCase{
		{name: "stderr is the message", result: failReply(128, " fatal: bad \n"), want: "worktree prune: exit 128: fatal: bad"},
		{name: "stdout is the fallback", result: worktree.Result{Stdout: "conflict\n", ExitCode: 1}, want: "worktree prune: exit 1: conflict"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type takenCase struct {
	name      string
	stderr    string
	wantTaken bool
}

func (c takenCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		if req.Args[0] == "rev-parse" {
			return okReply("abc\n")
		}
		return failReply(128, c.stderr)
	}}
	_, err := worktree.New(runner, &recorder{}, noRoots).AddBranch("/repo", "/wt", "x", "HEAD")
	var exists *worktree.BranchExistsError
	requireEqual(t, errors.As(err, &exists), c.wantTaken)
}

func TestAddFailuresThatMeanTheBranchIsTaken(t *testing.T) {
	cases := []takenCase{
		{name: "already exists", stderr: "fatal: a branch named 'x' already exists", wantTaken: true},
		{name: "already checked out", stderr: "fatal: 'x' is already checked out at '/y'", wantTaken: true},
		{name: "already used by worktree", stderr: "fatal: 'x' is already used by worktree at '/y'", wantTaken: true},
		{name: "case does not matter", stderr: "fatal: A branch named 'x' ALREADY EXISTS", wantTaken: true},
		{name: "other failures are not", stderr: "fatal: invalid reference: x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
