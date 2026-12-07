package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type PathFinder interface {
	FolderByPath(
		ctx context.Context,
		space string,
		path string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
	NearestOwned(
		ctx context.Context,
		space string,
		from string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
}
