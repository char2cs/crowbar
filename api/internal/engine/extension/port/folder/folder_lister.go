package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type FolderLister interface {
	List(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
	) (
		[]folder.Folder,
		error,
	)
}
