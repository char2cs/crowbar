package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Lister interface {
	List(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
	) (
		[]folder.Folder,
		error,
	)
}
