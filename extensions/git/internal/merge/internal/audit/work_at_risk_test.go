package audit_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
)

type riskCase struct {
	Name     string
	setup    func(f fixture.Fixture)
	worktree func(f fixture.Fixture) string
	removal  audit.Removal
	drop     string
	want     audit.Risk
}

func (tc riskCase) Run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	tc.setup(f)
	risk, err := f.Service().WorkAtRisk(audit.RiskRequest{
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

func childPath(f fixture.Fixture) string {
	return f.Child()
}

func emptyDirectory(f fixture.Fixture) string {
	return f.TempDir()
}

func noWorktree(fixture.Fixture) string {
	return ""
}

func dirtyChild(f fixture.Fixture) {
	f.Write(f.Child(), "a.txt", "changed\n")
	f.Write(f.Child(), "new.txt", "n\n")
}

func detachedCommit(f fixture.Fixture) {
	f.In(f.Child(), "checkout", "-q", "--detach")
	fixture.ChildWork(f)
}

func taggedChildWork(f fixture.Fixture) {
	fixture.ChildWork(f)
	f.In(f.Parent(), "tag", "kept", fixture.FeatBranch)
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
			setup:    fixture.ChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
		},
		{
			Name:     "drop-branch counts commits only the branch holds",
			setup:    fixture.ChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
			drop:     fixture.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "drop-branch counts nothing once another ref holds the commits",
			setup:    taggedChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
			drop:     fixture.FeatBranch,
		},
		{
			Name:     "a path without a checkout counts the branch tip in the repo",
			setup:    fixture.ChildWork,
			worktree: emptyDirectory,
			removal:  audit.RemovalForced,
			drop:     fixture.FeatBranch,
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
			setup:    fixture.ChildWork,
			worktree: noWorktree,
			removal:  audit.RemovalPlain,
			drop:     fixture.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func TestWorkAtRiskFailsOutsideARepository(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	_, err := f.Service().WorkAtRisk(audit.RiskRequest{
		Repo:       f.TempDir(),
		Removal:    audit.RemovalPlain,
		DropBranch: fixture.FeatBranch,
	})
	if err == nil {
		t.Fatal("expected an error outside a repository")
	}
}
