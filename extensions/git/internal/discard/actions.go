package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	ActionDiscard     = "git.discard"
	ActionDiscardDone = "git.discard-done"
	ActionWorkAtRisk  = "git.work-at-risk"
	ActionFolderLabel = "git.folder-label"
	ActionRemove      = "git.remove"
	ActionRemoveDone  = "git.remove-done"
)

func (s *discarding) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		ActionDiscard:     s.discardAction,
		ActionDiscardDone: s.discardAction,
		ActionWorkAtRisk:  s.workAtRiskAction,
		ActionFolderLabel: s.folderLabelAction,
		ActionRemove:      s.removeAction,
		ActionRemoveDone:  s.removeDoneAction,
	}
}

func ownedKey(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
