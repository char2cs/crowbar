package fixture

import (
	"path/filepath"

	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"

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
	Git() dep.Git
	Files() dep.Files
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

func New(
	t check.Reporter,
	repo *fake.Repo,
) Fixture {
	t.Helper()
	git := execGit{exec: repo.Process()}
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", FeatBranch, child)
	return &fixtureImpl{
		t:       t,
		repo:    repo,
		git:     git,
		service: merge.New(git, diskFiles{}, logger.New()),
		child:   child,
	}
}
