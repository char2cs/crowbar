package worktree_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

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
	listing   worktree.Result
	protected []string
	imported  []string
	want      []worktree.RemoteBranch
	wantError string
	wantWarn  bool
}

func (c remoteBranchesCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		if req.Args[0] == "fetch" && c.fetchFail {
			return failReply(128, "fatal: unreachable")
		}
		if req.Args[0] == "branch" {
			return c.listing
		}
		return okReply("")
	}}
	log := &recorder{}
	got, err := worktree.New(runner, log, noRoots).RemoteBranches("/repo", c.protected, c.imported)
	requireEqual(t, log.mentions("could not refresh origin"), c.wantWarn)
	requireEqual(t, runner.subcommands()[:2], []string{
		"fetch --prune origin",
		"branch -r --format=%(refname:short)",
	})
	requireEqual(t, runner.requests[0].Timeout, worktree.TimeoutFetchPrune)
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
			want: []worktree.RemoteBranch{
				{Name: "main"}, {Name: "feat/a"}, {Name: "release"}, {Name: "feat/b"},
			},
		},
		{
			name:      "protected first, imported flagged, order otherwise kept",
			listing:   okReply(remoteListing),
			protected: []string{"release", "main"},
			imported:  []string{"feat/a", "main"},
			want: []worktree.RemoteBranch{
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
			want:      []worktree.RemoteBranch{{Name: "main"}},
			wantWarn:  true,
		},
		{
			name:    "no remote branches is an empty list",
			listing: okReply(""),
		},
		{
			name:      "a failing listing is an error",
			listing:   failReply(128, "fatal: no repo"),
			wantError: "list remote branches: exit 128",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoteBranchesOfARealOrigin(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	got, err := r.service.RemoteBranches(r.repo.Dir(), []string{featBranch}, nil)
	requireNoError(t, err)
	requireEqual(t, got, []worktree.RemoteBranch{
		{Name: featBranch, Protected: true},
		{Name: mainBranch},
	})
}
