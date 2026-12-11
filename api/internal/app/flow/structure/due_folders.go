package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type DueFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
}
