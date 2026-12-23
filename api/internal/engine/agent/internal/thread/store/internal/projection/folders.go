package projection

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Folders interface {
	FolderOf(
		ctx context.Context,
		thread thread.ID,
	) (
		string,
		error,
	)
	OwnerOf(
		ctx context.Context,
		thread thread.ID,
	) (
		extension.ID,
		error,
	)
}
