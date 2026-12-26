package input

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func OwnedKey(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
