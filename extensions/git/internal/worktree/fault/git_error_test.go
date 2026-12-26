package fault_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type gitErrorCase struct {
	name   string
	result port.Result
	want   string
}

func (c gitErrorCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return c.result
	}}
	err := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).Prune("/repo")
	gitErr := requireAs[*fault.GitError](t, err)
	requireEqual(t, gitErr.ExitCode, c.result.ExitCode)
	requireEqual(t, err.Error(), c.want)
}

func TestGitErrorMessage(t *testing.T) {
	cases := []gitErrorCase{
		{name: "stderr is the message", result: failReply(128, " fatal: bad \n"), want: "worktree prune: exit 128: fatal: bad"},
		{name: "stdout is the fallback", result: port.Result{Stdout: "conflict\n", ExitCode: 1}, want: "worktree prune: exit 1: conflict"},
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
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		switch req.Args[0] {
		case "rev-parse":
			return okReply("abc\n")
		case "for-each-ref":
			return okReply("")
		}
		return failReply(128, c.stderr)
	}}
	_, err := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).AddBranch("/repo", "/wt", "x", "HEAD")
	var exists *fault.BranchExistsError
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

type scriptedRunner struct {
	reply    func(req port.Request) port.Result
	failure  error
	requests []port.Request
}

func (r *scriptedRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	r.requests = append(r.requests, req)
	if r.failure != nil {
		return port.Result{}, r.failure
	}
	return r.reply(req), nil
}

type recorder struct {
	messages []string
}

func (r *recorder) Warn(message string) {
	r.messages = append(r.messages, message)
}

func noRoots() []string {
	return nil
}

func requireAs[T error](
	t *testing.T,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("err = %v, want %T", err, target)
	}
	return target
}

func failReply(
	exit int,
	stderr string,
) port.Result {
	return port.Result{Stderr: stderr, ExitCode: exit}
}

func okReply(stdout string) port.Result {
	return port.Result{Stdout: stdout}
}

func TestIsNotWorktreeReadsGitsRefusal(t *testing.T) {
	missing := &fault.GitError{Message: "fatal: '/w' is not a working tree"}
	dirty := &fault.GitError{Message: "fatal: '/w' contains modified or untracked files"}
	if !missing.IsNotWorktree() || dirty.IsNotWorktree() {
		t.Fatalf("missing = %v, dirty = %v", missing.IsNotWorktree(), dirty.IsNotWorktree())
	}
}
