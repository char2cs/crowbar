package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func folderCall(
	ctx context.Context,
	space string,
	stored domainfolder.Folder,
) (
	call extension.CallContext,
) {
	call.SpaceID = space
	call.FolderID = stored.ID
	call.FolderKey = extension.FolderKey(stored.OwnerKey)
	call.TraceID, _ = domain.TraceIDFrom(ctx)
	return call
}
