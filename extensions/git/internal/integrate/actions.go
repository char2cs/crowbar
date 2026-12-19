package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	ActionMerge      = mergeKind
	ActionCommit     = "git.commit"
	ActionStrategy   = "git.set-merge-strategy"
	ActionReparent   = reparentKind
	retryNeedsFolder = "retry needs the folder to repair"
)

func (s *Service) Actions() (
	routes map[string]guest.ActionFunc,
	retry RetryFunc,
) {
	routes = map[string]guest.ActionFunc{
		ActionMerge:    s.mergeAction,
		ActionCommit:   s.commitAction,
		ActionStrategy: s.strategyAction,
		ActionReparent: s.reparentAction,
	}
	return routes, s.retryAction
}

func ownedKey(call guest.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
