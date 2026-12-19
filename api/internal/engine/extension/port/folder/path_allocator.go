package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type PathAllocator interface {
	AllocatePath(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		hint string,
		retryOf model.FolderKey,
	) (
		string,
		error,
	)
}
