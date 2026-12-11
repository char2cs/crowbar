package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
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
		domainfolder.Tree,
		error,
	)
}
