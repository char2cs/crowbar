package structure

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type CreateFolders interface {
	NearestOwned(
		ctx context.Context,
		space string,
		from string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
	Create(
		ctx context.Context,
		space string,
		id string,
		parent string,
		label string,
		index int,
	) (
		tree.Tree,
		error,
	)
}
