package audit_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/mergedisk"
	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

type riskCase struct {
	Name     string
	setup    func(f mergedisk.Fixture)
	worktree func(f mergedisk.Fixture) string
	removal  audit.Removal
	drop     string
	want     audit.Risk
}

func (tc riskCase) Run(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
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

func childPath(f mergedisk.Fixture) string {
	return f.Child()
}

func emptyDirectory(f mergedisk.Fixture) string {
	return f.TempDir()
}

func noWorktree(mergedisk.Fixture) string {
	return ""
}

func dirtyChild(f mergedisk.Fixture) {
	f.Write(f.Child(), "a.txt", "changed\n")
	f.Write(f.Child(), "new.txt", "n\n")
}

func detachedCommit(f mergedisk.Fixture) {
	f.In(f.Child(), "checkout", "-q", "--detach")
	mergedisk.ChildWork(f)
}

func taggedChildWork(f mergedisk.Fixture) {
	mergedisk.ChildWork(f)
	f.In(f.Parent(), "tag", "kept", mergescript.FeatBranch)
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
			setup:    mergedisk.ChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
		},
		{
			Name:     "drop-branch counts commits only the branch holds",
			setup:    mergedisk.ChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
			drop:     mergescript.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "drop-branch counts nothing once another ref holds the commits",
			setup:    taggedChildWork,
			worktree: childPath,
			removal:  audit.RemovalForced,
			drop:     mergescript.FeatBranch,
		},
		{
			Name:     "a path without a checkout counts the branch tip in the repo",
			setup:    mergedisk.ChildWork,
			worktree: emptyDirectory,
			removal:  audit.RemovalForced,
			drop:     mergescript.FeatBranch,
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
			setup:    mergedisk.ChildWork,
			worktree: noWorktree,
			removal:  audit.RemovalPlain,
			drop:     mergescript.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func TestWorkAtRiskFailsOutsideARepository(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	_, err := f.Service().WorkAtRisk(audit.RiskRequest{
		Repo:       f.TempDir(),
		Removal:    audit.RemovalPlain,
		DropBranch: mergescript.FeatBranch,
	})
	if err == nil {
		t.Fatal("expected an error outside a repository")
	}
}

var errUnreadable = errors.New("permission denied")

type unreadableFiles struct{}

func (unreadableFiles) Stat(string) (
	entry port.Entry,
	err error,
) {
	return port.Entry{}, errUnreadable
}

func TestWorkAtRiskFailsWhenTheCheckoutCannotBeRead(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	dirtyChild(f)
	auditor := audit.New(runner.New(f.Git(), unreadableFiles{}))
	_, err := auditor.WorkAtRisk(audit.RiskRequest{Repo: f.Parent(), Worktree: f.Child(), Removal: audit.RemovalForced})
	if !errors.Is(err, errUnreadable) {
		t.Fatalf("err = %v, want %v", err, errUnreadable)
	}
}
