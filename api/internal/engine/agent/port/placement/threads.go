package placement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Threads interface {
	FolderOf(
		ctx context.Context,
		thread thread.ID,
	) (
		string,
		error,
	)
	FoldersIn(
		ctx context.Context,
		space string,
	) (
		map[thread.ID]string,
		error,
	)
	OwnerOf(
		ctx context.Context,
		thread thread.ID,
	) (
		extension.ID,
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
