package worktree_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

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
`

type listCase struct {
	name   string
	reply  worktree.Result
	want   []worktree.Entry
	wantIs string
}

func (c listCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return c.reply
	}}
	service := worktree.New(runner, &recorder{}, noRoots)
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
			want: []worktree.Entry{
				{Path: "/repo", Head: "aaa111", Branch: "main"},
				{Path: "/wt/one", Head: "bbb222", Branch: "feat/one"},
				{Path: "/wt/gone", Head: "ccc333", Prunable: true},
				{Path: "/wt/bare-prunable", Head: "ddd444", Prunable: true},
			},
		},
		{name: "empty output has no entries", reply: okReply("\n")},
		{name: "a failing listing is an error", reply: failReply(128, "fatal: not a repo"), wantIs: "worktree list: exit 128: fatal: not a repo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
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
