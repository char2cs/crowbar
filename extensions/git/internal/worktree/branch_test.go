package worktree_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

func (r *rig) hasLocal(branch string) bool {
	r.t.Helper()
	exists, err := r.service.HasLocalBranch(r.repo.Dir(), branch)
	requireNoError(r.t, err)
	return exists
}

func (r *rig) hasTracking(branch string) bool {
	r.t.Helper()
	exists, err := r.service.HasTrackingBranch(r.repo.Dir(), branch)
	requireNoError(r.t, err)
	return exists
}

func (r *rig) onRemote(branch string) bool {
	r.t.Helper()
	onRemote, err := r.service.OnRemote(r.repo.Dir(), branch)
	requireNoError(r.t, err)
	return onRemote
}

type existsCase struct {
	name  string
	check func(r *rig) bool
	want  bool
}

func (c existsCase) run(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "local-only")
	requireEqual(t, c.check(r), c.want)
}

func TestBranchExists(t *testing.T) {
	cases := []existsCase{
		{name: "local branch present", check: func(r *rig) bool {
			return r.hasLocal("local-only")
		}, want: true},
		{name: "local branch absent", check: func(r *rig) bool {
			return r.hasLocal("nope")
		}},
		{name: "tracking branch present", check: func(r *rig) bool {
			return r.hasTracking(featBranch)
		}, want: true},
		{name: "tracking branch absent", check: func(r *rig) bool {
			return r.hasTracking("local-only")
		}},
		{name: "remote branch present", check: func(r *rig) bool {
			return r.service.HasRemoteBranch(r.repo.Dir(), featBranch)
		}, want: true},
		{name: "remote branch absent", check: func(r *rig) bool {
			return r.service.HasRemoteBranch(r.repo.Dir(), "local-only")
		}},
		{name: "on remote through the tracking ref", check: func(r *rig) bool {
			return r.onRemote(featBranch)
		}, want: true},
		{name: "on remote through ls-remote only", check: func(r *rig) bool {
			r.git("update-ref", "-d", "refs/remotes/origin/feat")
			return r.onRemote(featBranch)
		}, want: true},
		{name: "not on remote", check: func(r *rig) bool {
			return r.onRemote("local-only")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoteBranchCheckWithoutAnOriginIsFalse(t *testing.T) {
	r := newRig(t)
	requireEqual(t, r.service.HasRemoteBranch(r.repo.Dir(), mainBranch), false)
}

func TestBranchExistsPropagatesGitFailures(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return failReply("fatal: broken")
	}}
	service := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{})
	_, localErr := service.HasLocalBranch("/repo", "x")
	_, onRemoteErr := service.OnRemote("/repo", "x")
	requireKind[*fault.GitError](t, localErr)
	requireKind[*fault.GitError](t, onRemoteErr)
}

const porcelain = `worktree /repo
HEAD aaa111
branch refs/heads/main

worktree /wt/one
HEAD bbb222
branch refs/heads/feat/one

worktree /wt/gone
HEAD ccc333
detached
prunable gitdir file points to non-existent location

worktree /wt/bare-prunable
HEAD ddd444
prunable

worktree /wt/kept
HEAD eee555
locked

worktree /wt/why
HEAD fff666
locked on a removable disk

worktree /hub
bare
`

type listCase struct {
	name   string
	reply  port.Result
	want   []checkout.Entry
	wantIs string
}

func (c listCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return c.reply
	}}
	service := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{})
	got, err := service.List("/repo")
	if c.wantIs != "" {
		requireErrorContains(t, err, c.wantIs)
		return
	}
	requireNoError(t, err)
	requireEqual(t, got, c.want)
	requireEqual(t, runner.subcommands(), []string{"worktree list --porcelain"})
}

func TestList(t *testing.T) {
	cases := []listCase{
		{
			name:  "parses branch, detached and prunable entries",
			reply: okReply(porcelain),
			want: []checkout.Entry{
				{Path: "/repo", Head: "aaa111", Branch: "main"},
				{Path: "/wt/one", Head: "bbb222", Branch: "feat/one"},
				{Path: "/wt/gone", Head: "ccc333", Prunable: true},
				{Path: "/wt/bare-prunable", Head: "ddd444", Prunable: true},
				{Path: "/wt/kept", Head: "eee555", Locked: true},
				{Path: "/wt/why", Head: "fff666", Locked: true},
				{Path: "/hub", Bare: true},
			},
		},
		{name: "empty output has no entries", reply: okReply("\n")},
		{name: "a failing listing is an error", reply: failReply("fatal: not a repo"), wantIs: "worktree list: exit 128: fatal: not a repo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestListTellsADeletedWorktreeFromADeletedLockedOne(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("free"))
	r.git("worktree", "add", "--quiet", "-b", "held", r.path("held"))
	r.git("worktree", "lock", r.path("held"))
	requireNoError(t, os.RemoveAll(r.path("free")))
	requireNoError(t, os.RemoveAll(r.path("held")))
	entries, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, []bool{entries[1].Prunable, entries[1].Locked}, []bool{true, false})
	requireEqual(t, []bool{entries[2].Prunable, entries[2].Locked}, []bool{false, true})
}

func TestListSeesWorktreesGitCreated(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("one"))
	entries, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(entries), 2)
	requireEqual(t, entries[0].Branch, mainBranch)
	requireEqual(t, entries[1].Branch, featBranch)
	requireEqual(t, entries[1].Path, r.path("one"))
}

const remoteListing = `origin
origin/main
origin/feat/a
origin/feat/a
origin/release
origin/feat/b
local-only
`

type remoteBranchesCase struct {
	name      string
	fetchFail bool
	listing   port.Result
	protected []string
	imported  []string
	want      []checkout.RemoteBranch
	noOrigin  bool
	wantError string
	wantWarn  bool
}

func (c remoteBranchesCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		if req.Args[0] == "remote" && c.noOrigin {
			return failReply("error: No such remote 'origin'")
		}
		if req.Args[0] == "fetch" && c.fetchFail {
			return failReply("fatal: unreachable")
		}
		if req.Args[0] == "branch" {
			return c.listing
		}
		return okReply("")
	}}
	log := &recorder{}
	got, err := worktree.New(runner, log, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).RemoteBranches("/repo", c.protected, c.imported)
	requireEqual(t, log.mentions("could not refresh origin"), c.wantWarn)
	requireEqual(t, runner.subcommands()[:2], []string{
		"fetch --prune origin",
		"branch -r --format=%(refname:short)",
	})
	requireEqual(t, runner.requests[0].Timeout, port.TimeoutFetchPrune)
	if c.wantError != "" {
		requireErrorContains(t, err, c.wantError)
		return
	}
	requireNoError(t, err)
	requireEqual(t, got, c.want)
}

func TestRemoteBranches(t *testing.T) {
	cases := []remoteBranchesCase{
		{
			name:    "names lose origin/, duplicates and the alias go",
			listing: okReply(remoteListing),
			want: []checkout.RemoteBranch{
				{Name: "main"}, {Name: "feat/a"}, {Name: "release"}, {Name: "feat/b"},
			},
		},
		{
			name:      "protected first, imported flagged, order otherwise kept",
			listing:   okReply(remoteListing),
			protected: []string{"release", "main"},
			imported:  []string{"feat/a", "main"},
			want: []checkout.RemoteBranch{
				{Name: "main", Protected: true, Imported: true},
				{Name: "release", Protected: true},
				{Name: "feat/a", Imported: true},
				{Name: "feat/b"},
			},
		},
		{
			name:      "the cached refs are listed when the fetch fails",
			fetchFail: true,
			listing:   okReply("origin/main\n"),
			want:      []checkout.RemoteBranch{{Name: "main"}},
			wantWarn:  true,
		},
		{
			name:      "without an origin there is no remote to list",
			fetchFail: true,
			noOrigin:  true,
			listing:   okReply(""),
			wantError: "no remote named origin",
			wantWarn:  true,
		},
		{
			name:      "a failed fetch with nothing cached is an error",
			fetchFail: true,
			listing:   okReply(""),
			wantError: "fetch prune",
			wantWarn:  true,
		},
		{
			name:    "no remote branches is an empty list",
			listing: okReply(""),
		},
		{
			name:      "a failing listing is an error",
			listing:   failReply("fatal: no repo"),
			wantError: "list remote branches: exit 128",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoteBranchesOfARealOrigin(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	got, err := r.service.RemoteBranches(r.repo.Dir(), []string{featBranch}, nil)
	requireNoError(t, err)
	requireEqual(t, got, []checkout.RemoteBranch{
		{Name: featBranch, Protected: true},
		{Name: mainBranch},
	})
}
