package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/runner"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/settle"
)

type Service struct {
	*save.Committer
	*join.Merger
	*move.Reparenter
	*audit.Auditor
	*settle.Leaver
}

func New(
	git dep.Git,
	files dep.Files,
	logger dep.Logger,
) *Service {
	session := runner.NewSession(git, files, logger)
	leaver := &settle.Leaver{Session: session}
	return &Service{
		Committer:  &save.Committer{Session: session},
		Merger:     &join.Merger{Leaver: leaver},
		Reparenter: &move.Reparenter{Leaver: leaver},
		Auditor:    &audit.Auditor{Session: session},
		Leaver:     leaver,
	}
}
