package rule

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/trace"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func FolderCall(
	ctx context.Context,
	held space.Space,
	stored domainfolder.Folder,
) (
	call shape.CallContext,
) {
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	call.FolderID = stored.ID
	call.FolderKey = shape.FolderKey(stored.OwnerKey)
	call.TraceID, _ = trace.IDFrom(ctx)
	return call
}
