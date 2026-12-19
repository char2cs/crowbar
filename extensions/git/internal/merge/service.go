package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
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
