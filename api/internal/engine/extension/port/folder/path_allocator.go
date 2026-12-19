package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type PathAllocator interface {
	AllocatePath(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
		hint string,
		retryOf model.FolderKey,
	) (
		string,
		error,
	)
}
