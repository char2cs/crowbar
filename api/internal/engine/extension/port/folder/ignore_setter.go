package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type IgnoreSetter interface {
	SetIgnorePatterns(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		key model.FolderKey,
		patterns []string,
	) error
}
