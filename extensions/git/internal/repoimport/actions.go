package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	ActionAddRepo    = "git.add-repo"
	ActionRename     = "git.rename"
	ActionChangeIcon = "git.change-icon"
)

func (s *importService) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		ActionAddRepo:    s.adder.AddAction,
		ActionRename:     s.renamer.RenameAction,
		ActionChangeIcon: s.changer.ChangeIconAction,
	}
}
