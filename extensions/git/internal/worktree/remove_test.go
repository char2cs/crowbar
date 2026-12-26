package worktree_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

const (
	removeRepo = "/work/repo"
	removeRoot = "/h/projects"
	removePath = "/h/projects/a/wt"
)

type removeCase struct {
	name         string
	remove       func(s *worktree.Service)
	reply        port.Result
	wantCommands []string
	wantWarning  string
}

func (c removeCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return c.reply
	}}
	log := &recorder{}
	c.remove(worktree.New(runner, log, rootsOf(removeRoot), fake.OwnedWorktrees(), fake.DiskPaths{}))
	requireEqual(t, runner.subcommands(), c.wantCommands)
	if c.wantWarning == "" {
		requireEqual(t, log.messages, []string(nil))
		return
	}
	requireEqual(t, log.mentions(c.wantWarning), true)
}

func TestRemove(t *testing.T) {
	cases := []removeCase{
		{
			name:         "a worktree under a root is removed",
			remove:       func(s *worktree.Service) { s.Remove(removeRepo, removePath) },
			wantCommands: []string{"worktree remove " + removePath},
		},
		{
			name:         "force adds the flag",
			remove:       func(s *worktree.Service) { _ = s.ForceRemove(removeRepo, removePath) },
			wantCommands: []string{"worktree remove --force " + removePath},
		},
		{
			name:        "a checkout outside every root is left in place",
			remove:      func(s *worktree.Service) { _ = s.ForceRemove(removeRepo, "/home/me/code/wt") },
			wantWarning: "not a worktree Crowbar created; leaving it in place",
		},
		{
			name:        "the repository itself is never removed",
			remove:      func(s *worktree.Service) { _ = s.ForceRemove(removePath, removePath) },
			wantWarning: "leaving it in place",
		},
		{
			name:         "a failing remove is logged and the caller goes on",
			remove:       func(s *worktree.Service) { s.Remove(removeRepo, removePath) },
			reply:        failReply("fatal: not a working tree"),
			wantCommands: []string{"worktree remove " + removePath},
			wantWarning:  "worktree remove failed (continuing)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoveDeletesARealWorktree(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
	r.service.Remove(r.repo.Dir(), r.path("wt"))
	entries, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(entries), 1)
}

func TestRemovingAWorktreeThatWasNeverMadeWarnsNothing(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.ForceRemove(r.repo.Dir(), r.path("never-made")))
	requireEqual(t, r.log.messages, []string(nil))
}

func TestOnlyForceRemovesADirtyWorktree(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
	requireNoError(t, os.WriteFile(filepath.Join(r.path("wt"), "a.txt"), []byte("dirty\n"), 0o600))
	r.service.Remove(r.repo.Dir(), r.path("wt"))
	kept, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(kept), 2)
	requireEqual(t, r.log.mentions("worktree remove failed (continuing)"), true)
	requireNoError(t, r.service.ForceRemove(r.repo.Dir(), r.path("wt")))
	gone, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(gone), 1)
}

func TestForceRemoveReportsAWorktreeGitKeeps(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
	r.git("worktree", "lock", r.path("wt"))
	err := r.service.ForceRemove(r.repo.Dir(), r.path("wt"))
	requireErrorContains(t, err, "locked")
	_, statErr := os.Stat(r.path("wt"))
	requireNoError(t, statErr)
}

func TestPruneDropsWorktreesWhoseDirectoryIsGone(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("one"))
	requireNoError(t, os.RemoveAll(r.path("one")))
	before, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, before[1].Prunable, true)
	requireNoError(t, r.service.Prune(r.repo.Dir()))
	after, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(after), 1)
}

func TestPruneReportsGitFailure(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return failReply("fatal: no repo")
	}}
	err := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).Prune("/repo")
	requireKind[*fault.GitError](t, err)
}

type holderCase struct {
	name   string
	branch string
	setup  func(r *rig) (path string)
	want   checkout.HolderKind
}

func (c holderCase) run(t *testing.T) {
	r := newRig(t)
	path := c.setup(r)
	holder, err := r.service.ResolveHolder(r.repo.Dir(), c.branch)
	requireNoError(t, err)
	requireEqual(t, holder, checkout.Holder{Kind: c.want, Path: path})
}

func TestResolveHolder(t *testing.T) {
	cases := []holderCase{
		{name: "nobody holds it", branch: "free", setup: func(*rig) string { return "" }, want: checkout.Free},
		{name: "the main checkout holds it", branch: mainBranch, setup: func(r *rig) string { return r.repo.Dir() }, want: checkout.HeldByHome},
		{name: "a worktree Crowbar owns", branch: featBranch, setup: func(r *rig) string {
			r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
			r.owned = []string{r.path("wt") + "/"}
			return r.path("wt")
		}, want: checkout.HeldByManaged},
		{name: "the user's own checkout inside a root", branch: featBranch, setup: func(r *rig) string {
			r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("mine"))
			r.owned = []string{r.path("another")}
			return r.path("mine")
		}, want: checkout.HeldByExternal},
		{name: "a checkout outside every root", branch: featBranch, setup: func(r *rig) string {
			outside := filepath.Join(t.TempDir(), "outside")
			r.git("worktree", "add", "--quiet", "-b", featBranch, outside)
			return outside
		}, want: checkout.HeldByExternal},
		{name: "a sibling of a root is not under it", branch: featBranch, setup: func(r *rig) string {
			sibling := r.root + "-sibling"
			t.Cleanup(func() { _ = os.RemoveAll(sibling) })
			r.git("worktree", "add", "--quiet", "-b", featBranch, sibling)
			return sibling
		}, want: checkout.HeldByExternal},
		{name: "a gone worktree is pruned first", branch: featBranch, setup: func(r *rig) string {
			r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("gone"))
			requireNoError(t, os.RemoveAll(r.path("gone")))
			return ""
		}, want: checkout.Free},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestResolveHolderReportsAFailingListing(t *testing.T) {
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		if req.Args[1] == "list" {
			return failReply("fatal: broken")
		}
		return okReply("")
	}}
	_, err := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).ResolveHolder("/repo", "x")
	requireKind[*fault.GitError](t, err)
}

func TestResolveHolderKeepsGoingWhenThePruneFails(t *testing.T) {
	log := &recorder{}
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		if req.Args[1] == "prune" {
			return failReply("fatal: no prune")
		}
		return okReply("")
	}}
	holder, err := worktree.New(runner, log, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).ResolveHolder("/repo", "x")
	requireNoError(t, err)
	requireEqual(t, holder.Kind, checkout.Free)
	requireEqual(t, log.mentions("prune dead worktree registrations"), true)
}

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
	requireEqual(t, r.service.ParentStart(r.repo.Dir(), checkout.Parent{Branch: "dev"}), "dev")
}

func TestParentStartOnAnOriginBranchIsTheFreshOriginTip(t *testing.T) {
	r := newRigWithOrigin(t)
	r.advanceOrigin("moved on")
	got := r.service.ParentStart(r.repo.Dir(), checkout.Parent{Branch: mainBranch})
	requireEqual(t, got, r.git("rev-parse", "origin/main"))
	requireEqual(t, got == r.git("rev-parse", mainBranch), false)
}

func TestParentStartOfADetachedParentIsItsHead(t *testing.T) {
	r := newRig(t)
	requireEqual(
		t,
		r.service.ParentStart(r.repo.Dir(), checkout.Parent{Worktree: r.repo.Dir()}),
		r.git("rev-parse", "HEAD"),
	)
}

func TestParentStartWithNothingToStartFromIsEmpty(t *testing.T) {
	r := newRig(t)
	requireEqual(t, r.service.ParentStart(r.repo.Dir(), checkout.Parent{}), "")
}

type startFallbackCase struct {
	name     string
	failing  string
	wantWarn string
}

func (c startFallbackCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		if req.Args[0] == c.failing {
			return failReply("fatal: boom")
		}
		return okReply("origin-tip\n")
	}}
	log := &recorder{}
	got := worktree.New(runner, log, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).ParentStart("/repo", checkout.Parent{Branch: "dev"})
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
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return okReply("origin-tip\n")
	}}
	got := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).ParentStart("/repo", checkout.Parent{Branch: "dev"})
	requireEqual(t, got, "origin-tip")
	requireEqual(t, runner.subcommands(), []string{
		"ls-remote --heads origin dev",
		"fetch origin dev",
		"rev-parse --verify --quiet origin/dev",
	})
	requireEqual(t, runner.requests[0].Timeout, port.TimeoutRemoteCheck)
	requireEqual(t, runner.requests[1].Timeout, port.TimeoutFetch)
}

func TestDetachThenSwitchBack(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Detach(r.repo.Dir()))
	requireEqual(t, r.branchOf(r.repo.Dir()), "HEAD")
	requireNoError(t, r.service.Switch(r.repo.Dir(), mainBranch))
	requireEqual(t, r.branchOf(r.repo.Dir()), mainBranch)
}

func TestSwitchToAMissingBranchFails(t *testing.T) {
	r := newRig(t)
	requireErrorContains(t, r.service.Switch(r.repo.Dir(), "nope"), "switch: exit")
}

func TestDetachOutsideARepositoryFails(t *testing.T) {
	r := newRig(t)
	requireErrorContains(t, r.service.Detach(t.TempDir()), "switch --detach: exit")
}

type reattachCase struct {
	name       string
	prepare    func(r *rig)
	branch     string
	wantBranch string
}

func (c reattachCase) run(t *testing.T) {
	r := newRig(t)
	c.prepare(r)
	r.service.ReattachMain(r.repo.Dir(), c.branch)
	requireEqual(t, r.branchOf(r.repo.Dir()), c.wantBranch)
}

func TestReattachMain(t *testing.T) {
	cases := []reattachCase{
		{
			name:       "a main checkout detached at the branch tip is switched back",
			prepare:    func(r *rig) { r.git("switch", "--quiet", "--detach") },
			branch:     mainBranch,
			wantBranch: mainBranch,
		},
		{
			name:       "a main checkout on a branch is left alone",
			prepare:    func(r *rig) { r.git("switch", "--quiet", "-c", "other") },
			branch:     mainBranch,
			wantBranch: "other",
		},
		{
			name: "a main checkout detached elsewhere is left alone",
			prepare: func(r *rig) {
				r.git("switch", "--quiet", "--detach")
				r.commit("moved")
			},
			branch:     mainBranch,
			wantBranch: "HEAD",
		},
		{
			name:       "a branch that does not exist is ignored",
			prepare:    func(r *rig) { r.git("switch", "--quiet", "--detach") },
			branch:     "gone",
			wantBranch: "HEAD",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReattachMainOutsideARepositoryDoesNothing(t *testing.T) {
	r := newRig(t)
	r.service.ReattachMain(t.TempDir(), mainBranch)
	requireEqual(t, r.log.messages, []string(nil))
}

type listedCase struct {
	name    string
	entries []checkout.Entry
	want    checkout.Holder
}

func (c listedCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result { return okReply("") }}
	holder, err := worktree.New(runner, &recorder{}, rootsOf(removeRoot), fake.OwnedWorktrees(), fake.DiskPaths{}).HolderIn(removeRepo, c.entries, featBranch)
	requireNoError(t, err)
	requireEqual(t, holder, c.want)
	requireEqual(t, len(runner.subcommands()), 0)
}

func TestHolderInReadsAListingWithoutRunningGit(t *testing.T) {
	cases := []listedCase{
		{name: "nobody holds it", want: checkout.Holder{Kind: checkout.Free}},
		{
			name:    "the repository holds it",
			entries: []checkout.Entry{{Path: removeRepo, Branch: featBranch}},
			want:    checkout.Holder{Kind: checkout.HeldByHome, Path: removeRepo},
		},
		{
			name:    "a dead registration holds nothing",
			entries: []checkout.Entry{{Path: removePath, Branch: featBranch, Prunable: true}},
			want:    checkout.Holder{Kind: checkout.Free},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type unreadableOwnership struct {
	cause error
}

func (u unreadableOwnership) Created() (
	paths []string,
	err error,
) {
	return nil, u.cause
}

func (u unreadableOwnership) Stored(string) (
	paths []string,
	err error,
) {
	return nil, u.cause
}

func TestHolderInNeverCallsAHolderExternalWhenOwnershipCannotBeRead(t *testing.T) {
	unreadable := errors.New("folders")
	runner := &scriptedRunner{reply: func(port.Request) port.Result { return okReply("") }}
	service := worktree.New(runner, &recorder{}, noRoots, unreadableOwnership{cause: unreadable}, fake.DiskPaths{})
	entries := []checkout.Entry{{Path: removePath, Branch: featBranch}}
	holder, err := service.HolderIn(removeRepo, entries, featBranch)
	requireEqual(t, errors.Is(err, unreadable), true)
	requireEqual(t, holder, checkout.Holder{})
}

func TestRemovingAWorktreeGitForgotNamesTheFilesLeftOnDisk(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
	requireNoError(t, os.RemoveAll(filepath.Join(r.repo.Dir(), ".git", "worktrees", "wt")))
	requireNoError(t, r.service.ForceRemove(r.repo.Dir(), r.path("wt")))
	requireEqual(t, r.log.mentions("its files stay on disk: "+r.path("wt")), true)
}

type refusingPaths struct{}

func (refusingPaths) Exists(string) (
	exists bool,
	err error,
) {
	return false, problem.Refused("path is outside the allowed roots")
}

func (refusingPaths) Linked(string) (
	linked bool,
	err error,
) {
	return false, problem.Refused("path is outside the allowed roots")
}

func TestAFolderThatCannotBeLookedAtIsNeverRemoved(t *testing.T) {
	log := &recorder{}
	var ran []string
	runner := &scriptedRunner{reply: func(request port.Request) port.Result {
		ran = append(ran, request.Args[1])
		return okReply("")
	}}
	service := worktree.New(runner, log, rootsOf(removeRoot), fake.OwnedWorktrees(), refusingPaths{})
	requireNoError(t, service.ForceRemove(removeRepo, removePath))
	requireEqual(t, ran, []string{"prune"})
	requireEqual(t, len(log.messages), 1)
}

type vanishedRunner struct{}

func (vanishedRunner) Run(port.Request) (
	result port.Result,
	err error,
) {
	return port.Result{}, problem.Error{Kind: problem.KindNotFound, Message: "no such file"}
}

func TestRemovingAWorktreeOfARepositoryThatIsGoneDoesNotBlockDeletion(t *testing.T) {
	log := &recorder{}
	service := worktree.New(vanishedRunner{}, log, rootsOf(removeRoot), fake.OwnedWorktrees(), fake.DiskPaths{})
	requireNoError(t, service.ForceRemove(removeRepo, removePath))
	requireEqual(t, log.mentions("its worktree stays on disk: "+removePath), true)
}
