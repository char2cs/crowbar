package folderport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type FoldersCreations interface {
	CreatedThread(
		ctx context.Context,
		id thread.ID,
	) bool

	CreatedFolder(
		ctx context.Context,
		key model.FolderKey,
	) bool

	RecordFolder(
		ctx context.Context,
		key model.FolderKey,
	)
}
