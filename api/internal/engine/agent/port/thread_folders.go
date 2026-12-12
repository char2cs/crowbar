package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ThreadFolders interface {
	FolderOf(
		ctx context.Context,
		thread domain.ThreadID,
	) (
		string,
		error,
	)
	ThreadsIn(
		ctx context.Context,
		owner domain.ExtensionID,
		space string,
		key folder.Key,
	) (
		[]domain.ThreadID,
		error,
	)
}
