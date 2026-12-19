package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
)

type Service interface {
	Commit(req CommitRequest) error
	Merge(req Request) (
		outcome Outcome,
		err error,
	)
	Reparent(req ReparentRequest) (
		outcome Outcome,
		err error,
	)
	WorkAtRisk(req RiskRequest) (
		risk Risk,
		err error,
	)
}

type service struct {
	save.Committer
	join.Merger
	move.Reparenter
	audit.Auditor
}

func New(
	git Git,
	files Files,
	logger Logger,
) Service {
	session := runner.New(git, files)
	leaver := settle.New(session)
	return service{
		Committer:  save.New(session),
		Merger:     join.New(session, leaver, logger),
		Reparenter: move.New(leaver, session),
		Auditor:    audit.New(session),
	}
}
