package mergedisk

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

type Fixture interface {
	Layout
	Wires
	Edit
	Look
}

type fixtureImpl struct {
	t       assertion.Reporter
	repo    *fake.Repo
	git     gitport.Git
	service merge.Service
	child   string
}

func NewFixture(
	t assertion.Reporter,
	repo *fake.Repo,
) Fixture {
	t.Helper()
	git := gitport.Git{Exec: repo.Process()}
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", mergescript.FeatBranch, child)
	return &fixtureImpl{
		t:       t,
		repo:    repo,
		git:     git,
		service: merge.New(git, diskFiles(osStat), mergescript.NewRecorder()),
		child:   child,
	}
}

func (f *fixtureImpl) Parent() string {
	return f.repo.Dir()
}

func (f *fixtureImpl) Child() string {
	return f.child
}

func (f *fixtureImpl) TempDir() string {
	return f.t.TempDir()
}

func (f *fixtureImpl) Git() dep.Git {
	return f.git
}

func (f *fixtureImpl) Files() dep.Files {
	return diskFiles(osStat)
}

func (f *fixtureImpl) Service() merge.Service {
	return f.service
}

func (f *fixtureImpl) In(
	dir string,
	args ...string,
) string {
	f.t.Helper()
	result, err := f.git.Run(dir, args...)
	if err != nil || result.ExitCode != 0 {
		f.t.Fatalf("git %s in %s: exit %d (%v): %s", strings.Join(args, " "), dir, result.ExitCode, err, result.Stderr)
	}
	return strings.TrimSpace(result.Stdout)
}

func (f *fixtureImpl) Write(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), mergescript.DirMode); err != nil {
		f.t.Fatalf("create directory for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), mergescript.FileMode); err != nil {
		f.t.Fatalf("write %s: %v", name, err)
	}
}

func (f *fixtureImpl) Commit(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	f.Write(dir, name, content)
	f.In(dir, "add", "--", name)
	f.In(dir, "commit", "-q", "-m", "change "+name)
}

func (f *fixtureImpl) Exists(
	dir string,
	name string,
) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func (f *fixtureImpl) RequireClean(dir string) {
	f.t.Helper()
	if status := f.In(dir, "status", "--porcelain"); status != "" {
		f.t.Fatalf("%s not clean: %q", dir, status)
	}
}

func ChildWork(f Fixture) {
	f.Commit(f.Child(), "b.txt", "b\n")
}
