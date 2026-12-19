package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadFolders interface {
	FolderOf(
		ctx context.Context,
		thread thread.ID,
	) (
		string,
		error,
	)
	ThreadsIn(
		ctx context.Context,
		owner extension.ID,
		space string,
		key folder.Key,
	) (
		[]thread.ID,
		error,
	)
}
