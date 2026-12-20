package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type Service interface {
	Commit(req save.CommitRequest) error
	Merge(req plan.Request) (
		outcome plan.Outcome,
		err error,
	)
	Reparent(req move.ReparentRequest) (
		outcome plan.Outcome,
		err error,
	)
	WorkAtRisk(req audit.RiskRequest) (
		risk audit.Risk,
		err error,
	)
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
		Auditor:    audit.New(session),
	}
}
