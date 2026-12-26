package commit_test

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

func newCommitter(w *integration.World) commit.Runner {
	return commit.New(run.New(w.Deps()))
}
