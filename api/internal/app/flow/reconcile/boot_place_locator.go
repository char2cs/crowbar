package reconcile

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type BootPlaceLocator interface {
	FolderByPath(
		ctx context.Context,
		space string,
		path string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
}
