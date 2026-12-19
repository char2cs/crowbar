package audit_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/joinfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
)

type riskCase struct {
	Name     string
	setup    func(f *rootfix.Fixture)
	worktree func(f *rootfix.Fixture) string
	removal  audit.Removal
	drop     string
	want     audit.Risk
}

func (tc riskCase) Run(t *testing.T) {
	f := rootfix.NewFixture(t)
	tc.setup(f)
	risk, err := f.Service.WorkAtRisk(audit.RiskRequest{
		Repo:       f.Parent(),
		Worktree:   tc.worktree(f),
		Removal:    tc.removal,
		DropBranch: tc.drop,
	})
	if err != nil {
		t.Fatalf("work at risk: %v", err)
	}
	if risk != tc.want {
		t.Fatalf("risk = %+v, want %+v", risk, tc.want)
	}
}

func childPath(f *rootfix.Fixture) string {
	return f.Child
}

func emptyDirectory(f *rootfix.Fixture) string {
	return f.T.TempDir()
}

func noWorktree(*rootfix.Fixture) string {
	return ""
}

func dirtyChild(f *rootfix.Fixture) {
	f.Write(f.Child, "a.txt", "changed\n")
	f.Write(f.Child, "new.txt", "n\n")
}

func detachedCommit(f *rootfix.Fixture) {
	f.In(f.Child, "checkout", "-q", "--detach")
	joinfix.ChildWork(f)
}

func taggedChildWork(f *rootfix.Fixture) {
	joinfix.ChildWork(f)
	f.In(f.Parent(), "tag", "kept", rootfix.FeatBranch)
}

func TestWorkAtRisk(t *testing.T) {
	cases := []riskCase{
		{
			Name:     "forced removal counts uncommitted files",
			setup:    dirtyChild,
			worktree: childPath,
			removal:  audit.RemovalForced,
			want:     audit.Risk{UncommittedFiles: 2},
		},
		{
			Name:     "plain removal ignores uncommitted files",
			setup:    dirtyChild,
			worktree: childPath,
			removal:  audit.RemovalPlain,
		},
		{
			Name:     "keep-branch counts head commits no ref holds",
			setup:    detachedCommit,
			worktree: childPath,
			removal:  audit.RemovalForced,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "keep-branch counts nothing for a commit a branch holds",
			setup:    joinfix.ChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
		},
		{
			Name:     "drop-branch counts commits only the branch holds",
			setup:    joinfix.ChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
			drop:     rootfix.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "drop-branch counts nothing once another ref holds the commits",
			setup:    taggedChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
			drop:     rootfix.FeatBranch,
		},
		{
			Name:     "a path without a checkout counts the branch tip in the repo",
			setup:    joinfix.ChildWork,
			worktree: emptyDirectory,
			removal:  audit.RemovalForced,
			drop:     rootfix.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "a path without a checkout and no branch to drop counts nothing",
			setup:    detachedCommit,
			worktree: emptyDirectory,
			removal:  audit.RemovalForced,
		},
		{
			Name:     "a checkout left in place counts nothing",
			setup:    dirtyChild,
			worktree: noWorktree,
			removal:  audit.RemovalForced,
		},
		{
			Name:     "a checkout left in place still counts a dropped tip",
			setup:    joinfix.ChildWork,
			worktree: noWorktree,
			removal:  audit.RemovalPlain,
			drop:     rootfix.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func TestWorkAtRiskFailsOutsideARepository(t *testing.T) {
	f := rootfix.NewFixture(t)
	_, err := f.Service.WorkAtRisk(audit.RiskRequest{
		Repo:       f.T.TempDir(),
		Removal:    audit.RemovalPlain,
		DropBranch: rootfix.FeatBranch,
	})
	if err == nil {
		t.Fatal("expected an error outside a repository")
	}
}
