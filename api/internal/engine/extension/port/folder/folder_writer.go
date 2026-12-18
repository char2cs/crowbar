package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type FolderWriter interface {
	Upsert(
		ctx context.Context,
		owner domain.ExtensionID,
		spec model.FolderSpec,
		expectedRev uint64,
	) (
		folder.Folder,
		error,
	)

	Remove(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
		key model.FolderKey,
	) error
}
