package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type MoveFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Move(
		ctx context.Context,
		space string,
		id string,
		parent string,
		index int,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
	Reorder(
		ctx context.Context,
		space string,
		id string,
		index int,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
}
