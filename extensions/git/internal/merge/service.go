package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type Service interface {
	save.Committer
	join.Merger
	move.Reparenter
	audit.Probe
}

func New(
	git dep.Git,
	files dep.Files,
	logger dep.Logger,
) Service {
	session := runner.New(git, files)
	leaver := settle.New(session)
	return mergeService{
		Committer:  save.New(session),
		Merger:     join.New(session, leaver, logger),
		Reparenter: move.New(leaver, session),
		Probe:      audit.New(session),
	}
}
