package structure

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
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
	call.TraceID, _ = trace.IDFrom(ctx)
	return call
}
