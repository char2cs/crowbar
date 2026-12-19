package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const ActionStatus = "git.status"

func (s *Service) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{ActionStatus: s.statusAction}
}

func ownedKey(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
