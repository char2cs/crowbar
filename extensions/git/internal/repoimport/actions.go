package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	ActionAddRepo    = "git.add-repo"
	ActionRename     = "git.rename"
	ActionChangeIcon = "git.change-icon"
)

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		ActionAddRepo:    s.addAction,
		ActionRename:     s.renameAction,
		ActionChangeIcon: s.changeIconAction,
	}
}
