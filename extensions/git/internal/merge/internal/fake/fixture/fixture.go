package fixture

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/logger"
)

const (
	MainBranch    = "main"
	FeatBranch    = "feat"
	SquashSubject = "Squash merge feat"
	fileMode      = 0o600
	dirMode       = 0o750
)

type Fixture interface {
	Parent() string
	Child() string
	TempDir() string
	Service() merge.Service
	Git() merge.Git
	Files() merge.Files
	In(
		dir string,
		args ...string,
	) string
	Write(
		dir string,
		name string,
		content string,
	)
	Commit(
		dir string,
		name string,
		content string,
	)
	Exists(
		dir string,
		name string,
	) bool
	RequireClean(dir string)
}

type fixture struct {
	t       check.Reporter
	repo    *fake.Repo
	git     execGit
	service merge.Service
	child   string
}

func New(
	t check.Reporter,
	repo *fake.Repo,
) Fixture {
	t.Helper()
	git := execGit{exec: repo.Process()}
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", FeatBranch, child)
	return &fixture{
		t:       t,
		repo:    repo,
		git:     git,
		service: merge.New(git, diskFiles{}, logger.New()),
		child:   child,
	}
}

func (f *fixture) Parent() string {
	return f.repo.Dir()
}

func (f *fixture) Child() string {
	return f.child
}

func (f *fixture) TempDir() string {
	return f.t.TempDir()
}

func (f *fixture) Git() merge.Git {
	return f.git
}

func (f *fixture) Files() merge.Files {
	return diskFiles{}
}

func (f *fixture) Service() merge.Service {
	return f.service
}

func (f *fixture) In(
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

func (f *fixture) Write(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		f.t.Fatalf("create directory for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
		f.t.Fatalf("write %s: %v", name, err)
	}
}

func (f *fixture) Commit(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	f.Write(dir, name, content)
	f.In(dir, "add", "--", name)
	f.In(dir, "commit", "-q", "-m", "change "+name)
}

func (f *fixture) Exists(
	dir string,
	name string,
) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func (f *fixture) RequireClean(dir string) {
	f.t.Helper()
	if status := f.In(dir, "status", "--porcelain"); status != "" {
		f.t.Fatalf("%s not clean: %q", dir, status)
	}
}
