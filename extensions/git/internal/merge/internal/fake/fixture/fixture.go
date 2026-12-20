package fixture

import (
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture/seam"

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
	seam.Layout
	seam.Wires
	seam.Edit
	seam.Look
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
		service: merge.New(git, diskFiles(osStat), logger.New()),
		child:   child,
	}
}
