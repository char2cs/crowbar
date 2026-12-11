package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type SpaceFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Forget(
		ctx context.Context,
		space string,
	) error
}
