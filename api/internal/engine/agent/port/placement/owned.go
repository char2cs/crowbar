package placement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Owned interface {
	FolderID(
		ctx context.Context,
		owner extension.ID,
		space string,
		key folder.Key,
	) (
		string,
		error,
	)
	TargetID(
		ctx context.Context,
		owner extension.ID,
		space string,
		key folder.Key,
	) (
		string,
		error,
	)
	KeyOf(
		ctx context.Context,
		folderID string,
	) (
		folder.Key,
		error,
	)
}
