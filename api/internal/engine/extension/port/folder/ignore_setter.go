package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type IgnoreSetter interface {
	SetIgnorePatterns(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
		key model.FolderKey,
		patterns []string,
	) error
}
