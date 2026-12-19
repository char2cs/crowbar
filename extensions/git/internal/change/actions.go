package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const ActionStatus = "git.status"

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{ActionStatus: s.statusAction}
}

func ownedKey(call guest.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
