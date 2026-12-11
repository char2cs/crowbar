package structure

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func folderCall(
	space string,
	stored domainfolder.Folder,
) (
	call extension.CallContext,
) {
	call.SpaceID = space
	call.FolderID = stored.ID
	call.FolderKey = extension.FolderKey(stored.OwnerKey)
	return call
}
