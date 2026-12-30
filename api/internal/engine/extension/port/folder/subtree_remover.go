package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type SubtreeRemover interface {
	RemoveWithThreads(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		key model.FolderKey,
	) error
}
