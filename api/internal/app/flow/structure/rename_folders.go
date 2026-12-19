package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type RenameFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) (
		tree.Tree,
		error,
	)
}
