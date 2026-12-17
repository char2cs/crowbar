package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type DeliverFolders interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) (
		found folder.Folder,
		ok bool,
		err error,
	)

	FolderByPath(
		ctx context.Context,
		space string,
		path string,
	) (
		found folder.Folder,
		ok bool,
		err error,
	)
}
