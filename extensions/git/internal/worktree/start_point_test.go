package worktree_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func (r *rig) advanceOrigin(message string) {
	r.t.Helper()
	other := filepath.Join(r.t.TempDir(), "other")
	r.git("clone", "--quiet", r.origin, other)
	r.git("-C", other, "commit", "--quiet", "--allow-empty", "-m", message)
	r.git("-C", other, "push", "--quiet", "origin", mainBranch)
}

func TestParentStartOnALocalOnlyBranchIsTheBranch(t *testing.T) {
	r := newRig(t)
	r.git("branch", "dev")
	requireEqual(t, r.service.ParentStart(r.repo.Dir(), worktree.Parent{Branch: "dev"}), "dev")
}

func TestParentStartOnAnOriginBranchIsTheFreshOriginTip(t *testing.T) {
	r := newRigWithOrigin(t)
	r.advanceOrigin("moved on")
	got := r.service.ParentStart(r.repo.Dir(), worktree.Parent{Branch: mainBranch})
	requireEqual(t, got, r.git("rev-parse", "origin/main"))
	requireEqual(t, got == r.git("rev-parse", mainBranch), false)
}

func TestParentStartOfADetachedParentIsItsHead(t *testing.T) {
	r := newRig(t)
	requireEqual(
		t,
		r.service.ParentStart(r.repo.Dir(), worktree.Parent{Worktree: r.repo.Dir()}),
		r.git("rev-parse", "HEAD"),
	)
}

func TestParentStartWithNothingToStartFromIsEmpty(t *testing.T) {
	r := newRig(t)
	requireEqual(t, r.service.ParentStart(r.repo.Dir(), worktree.Parent{}), "")
}

type startFallbackCase struct {
	name     string
	failing  string
	wantWarn string
}

func (c startFallbackCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		if req.Args[0] == c.failing {
			return failReply(128, "fatal: boom")
		}
		return okReply("origin-tip\n")
	}}
	log := &recorder{}
	got := worktree.New(runner, log, noRoots).ParentStart("/repo", worktree.Parent{Branch: "dev"})
	requireEqual(t, got, "dev")
	requireEqual(t, log.mentions(c.wantWarn), true)
}

func TestParentStartFallsBackToTheLocalBranch(t *testing.T) {
	cases := []startFallbackCase{
		{name: "fetch fails", failing: "fetch", wantWarn: "could not fetch parent from origin"},
		{name: "origin ref is unresolved", failing: "rev-parse", wantWarn: "origin parent ref unresolved"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestParentStartFetchesTheParentBeforeResolvingIt(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return okReply("origin-tip\n")
	}}
	got := worktree.New(runner, &recorder{}, noRoots).ParentStart("/repo", worktree.Parent{Branch: "dev"})
	requireEqual(t, got, "origin-tip")
	requireEqual(t, runner.subcommands(), []string{
		"ls-remote --heads origin dev",
		"fetch origin dev",
		"rev-parse --verify --quiet origin/dev",
	})
	requireEqual(t, runner.requests[0].Timeout, worktree.TimeoutRemoteCheck)
	requireEqual(t, runner.requests[1].Timeout, worktree.TimeoutFetch)
}
