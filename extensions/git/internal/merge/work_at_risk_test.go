package merge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type riskCase struct {
	name     string
	setup    func(f *fixture)
	worktree func(f *fixture) string
	removal  merge.Removal
	drop     string
	want     merge.Risk
}

func (tc riskCase) run(t *testing.T) {
	f := newFixture(t)
	tc.setup(f)
	risk, err := f.service.WorkAtRisk(merge.RiskRequest{
		Repo:       f.parent(),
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

func childPath(f *fixture) string {
	return f.child
}

func emptyDirectory(f *fixture) string {
	return f.t.TempDir()
}

func noWorktree(*fixture) string {
	return ""
}

func dirtyChild(f *fixture) {
	f.write(f.child, "a.txt", "changed\n")
	f.write(f.child, "new.txt", "n\n")
}

func detachedCommit(f *fixture) {
	f.in(f.child, "checkout", "-q", "--detach")
	childWork(f)
}

func taggedChildWork(f *fixture) {
	childWork(f)
	f.in(f.parent(), "tag", "kept", featBranch)
}

func TestWorkAtRisk(t *testing.T) {
	cases := []riskCase{
		{
			name:     "forced removal counts uncommitted files",
			setup:    dirtyChild,
			worktree: childPath,
			removal:  merge.RemovalForced,
			want:     merge.Risk{UncommittedFiles: 2},
		},
		{
			name:     "plain removal ignores uncommitted files",
			setup:    dirtyChild,
			worktree: childPath,
			removal:  merge.RemovalPlain,
		},
		{
			name:     "keep-branch counts head commits no ref holds",
			setup:    detachedCommit,
			worktree: childPath,
			removal:  merge.RemovalForced,
			want:     merge.Risk{UnmergedCommits: 1},
		},
		{
			name:     "keep-branch counts nothing for a commit a branch holds",
			setup:    childWork,
			worktree: childPath,
			removal:  merge.RemovalForced,
		},
		{
			name:     "drop-branch counts commits only the branch holds",
			setup:    childWork,
			worktree: childPath,
			removal:  merge.RemovalForced,
			drop:     featBranch,
			want:     merge.Risk{UnmergedCommits: 1},
		},
		{
			name:     "drop-branch counts nothing once another ref holds the commits",
			setup:    taggedChildWork,
			worktree: childPath,
			removal:  merge.RemovalForced,
			drop:     featBranch,
		},
		{
			name:     "a path without a checkout counts the branch tip in the repo",
			setup:    childWork,
			worktree: emptyDirectory,
			removal:  merge.RemovalForced,
			drop:     featBranch,
			want:     merge.Risk{UnmergedCommits: 1},
		},
		{
			name:     "a path without a checkout and no branch to drop counts nothing",
			setup:    detachedCommit,
			worktree: emptyDirectory,
			removal:  merge.RemovalForced,
		},
		{
			name:     "a checkout left in place counts nothing",
			setup:    dirtyChild,
			worktree: noWorktree,
			removal:  merge.RemovalForced,
		},
		{
			name:     "a checkout left in place still counts a dropped tip",
			setup:    childWork,
			worktree: noWorktree,
			removal:  merge.RemovalPlain,
			drop:     featBranch,
			want:     merge.Risk{UnmergedCommits: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorkAtRiskFailsOutsideARepository(t *testing.T) {
	f := newFixture(t)
	_, err := f.service.WorkAtRisk(merge.RiskRequest{
		Repo:       f.t.TempDir(),
		Removal:    merge.RemovalPlain,
		DropBranch: featBranch,
	})
	if err == nil {
		t.Fatal("expected an error outside a repository")
	}
}
