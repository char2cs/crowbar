package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type OptionsSetter interface {
	SetOptions(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		key model.FolderKey,
		options option.Options,
	) error
}
