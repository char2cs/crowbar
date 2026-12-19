package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type FolderWriter interface {
	Upsert(
		ctx context.Context,
		owner extension.ID,
		spec model.FolderSpec,
		expectedRev uint64,
	) (
		folder.Folder,
		error,
	)

	Remove(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		key model.FolderKey,
	) error
}
