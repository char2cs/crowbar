package audit_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/mergedisk"
	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

type riskCase struct {
	Name     string
	setup    func(f mergedisk.Fixture)
	worktree func(f mergedisk.Fixture) string
	drop     string
	want     audit.Risk
}

func (tc riskCase) Run(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	tc.setup(f)
	risk, err := f.Service().WorkAtRisk(audit.RiskRequest{
		Repo:       f.Parent(),
		Worktree:   tc.worktree(f),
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
			Name:     "a checkout being removed counts uncommitted files",
			setup:    dirtyChild,
			worktree: childPath,
			want:     audit.Risk{UncommittedFiles: 2},
		},
		{
			Name:     "keep-branch counts head commits no ref holds",
			setup:    detachedCommit,
			worktree: childPath,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "keep-branch counts nothing for a commit a branch holds",
			setup:    mergedisk.ChildWork,
			worktree: childPath,
		},
		{
			Name:     "drop-branch counts commits only the branch holds",
			setup:    mergedisk.ChildWork,
			worktree: childPath,
			drop:     mergescript.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "drop-branch counts nothing once another ref holds the commits",
			setup:    taggedChildWork,
			worktree: childPath,
			drop:     mergescript.FeatBranch,
		},
		{
			Name:     "a path without a checkout counts the branch tip in the repo",
			setup:    mergedisk.ChildWork,
			worktree: emptyDirectory,
			drop:     mergescript.FeatBranch,
			want:     audit.Risk{UnmergedCommits: 1},
		},
		{
			Name:     "a path without a checkout and no branch to drop counts nothing",
			setup:    detachedCommit,
			worktree: emptyDirectory,
		},
		{
			Name:     "a checkout left in place counts nothing",
			setup:    dirtyChild,
			worktree: noWorktree,
		},
		{
			Name:     "a checkout left in place still counts a dropped tip",
			setup:    mergedisk.ChildWork,
			worktree: noWorktree,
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

func (unreadableFiles) Read(
	string,
	uint64,
	uint32,
) (
	data []byte,
	err error,
) {
	return nil, errUnreadable
}

func TestWorkAtRiskFailsWhenTheCheckoutCannotBeRead(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	dirtyChild(f)
	auditor := audit.New(runner.New(f.Git(), unreadableFiles{}))
	_, err := auditor.WorkAtRisk(audit.RiskRequest{Repo: f.Parent(), Worktree: f.Child()})
	if !errors.Is(err, errUnreadable) {
		t.Fatalf("err = %v, want %v", err, errUnreadable)
	}
}

func TestWorkAtRiskOfAFolderNeverMadeCountsNoCheckout(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	auditor := audit.New(runner.New(f.Git(), unreadableFiles{}))
	risk, err := auditor.WorkAtRisk(audit.RiskRequest{Repo: f.Parent(), Worktree: filepath.Join(f.TempDir(), "never-made")})
	if err != nil || risk != (audit.Risk{}) {
		t.Fatalf("risk = %+v, err = %v", risk, err)
	}
}

type diskStat struct{}

func (diskStat) Stat(path string) (
	entry port.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return port.Entry{}, err
}

func (diskStat) Read(
	path string,
	_ uint64,
	_ uint32,
) (
	data []byte,
	err error,
) {
	return os.ReadFile(path)
}

type rewordedGit struct {
	dep.Git
	words string
}

func (g rewordedGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Git.Run(dir, args...)
	return g.reworded(result), err
}

func (g rewordedGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Git.Stream(dir, out, args...)
	return g.reworded(result), err
}

func (g rewordedGit) reworded(result cli.Result) cli.Result {
	if result.ExitCode != 0 {
		result.Stderr = g.words
	}
	return result
}

type wordingCase struct {
	name  string
	words string
}

func (tc wordingCase) run(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	dirtyChild(f)
	admin := strings.TrimSpace(strings.TrimPrefix(readText(t, filepath.Join(f.Child(), ".git")), "gitdir:"))
	if err := os.RemoveAll(admin); err != nil {
		t.Fatal(err)
	}
	auditor := audit.New(runner.New(rewordedGit{Git: f.Git(), words: tc.words}, diskStat{}))
	risk, err := auditor.WorkAtRisk(audit.RiskRequest{Repo: f.Parent(), Worktree: f.Child()})
	if err != nil || risk != (audit.Risk{}) {
		t.Fatalf("risk = %+v, err = %v", risk, err)
	}
}

func TestWorkAtRiskOfFilesGitNoLongerTracksDoesNotBlockRemoval(t *testing.T) {
	cases := []wordingCase{
		{name: "older git", words: "fatal: not a git repository: /gone"},
		{name: "newer git", words: "fatal: gitfile does not point to a valid repository: /wt/.git"},
		{name: "translated", words: "Schwerwiegend: Kein Git-Repository"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func readText(
	t *testing.T,
	path string,
) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestWorkAtRiskIsUnknownWhenTheWorktreeRecordCannotBeRead(t *testing.T) {
	assertion.RequirePermissionEnforcement(t)
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	dirtyChild(f)
	admin := strings.TrimSpace(strings.TrimPrefix(readText(t, filepath.Join(f.Child(), ".git")), "gitdir:"))
	lock(t, filepath.Dir(admin))
	risk, err := f.Service().WorkAtRisk(audit.RiskRequest{Repo: f.Parent(), Worktree: f.Child()})
	if err == nil {
		t.Fatalf("risk = %+v for work git could not look at", risk)
	}
}

func lock(
	t *testing.T,
	dir string,
) {
	t.Helper()
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Error(err)
		}
	})
}

func TestWorkAtRiskStillBlocksWhenOnlySomethingInsideIsBroken(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	f.In(f.Child(), "update-index", "--add", "--cacheinfo", "160000,1111111111111111111111111111111111111111,sub")
	broken := filepath.Join(f.Child(), "sub")
	if err := os.MkdirAll(broken, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(broken, ".git"), []byte("gitdir: /nowhere\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := f.Service().WorkAtRisk(audit.RiskRequest{Repo: fake.NewRepo(t).Dir(), Worktree: f.Child()})
	if err == nil {
		t.Fatal("a worktree git still reads was taken for leftover files")
	}
}

func TestWorkAtRiskOfARepositoryThatIsGoneDoesNotBlockRemoval(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	dirtyChild(f)
	if err := os.Rename(f.Parent(), filepath.Join(f.TempDir(), "moved")); err != nil {
		t.Fatal(err)
	}
	risk, err := f.Service().WorkAtRisk(audit.RiskRequest{Repo: f.Parent(), Worktree: f.Child(), DropBranch: mergescript.FeatBranch})
	if err != nil || risk != (audit.Risk{}) {
		t.Fatalf("risk = %+v, err = %v; the files stay on disk, nothing is lost", risk, err)
	}
}
