package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/trace"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func folderCall(
	ctx context.Context,
	space string,
	stored domainfolder.Folder,
) (
	call shape.CallContext,
) {
	call.SpaceID = space
	call.FolderID = stored.ID
	call.FolderKey = shape.FolderKey(stored.OwnerKey)
	call.TraceID, _ = trace.IDFrom(ctx)
	return call
}
