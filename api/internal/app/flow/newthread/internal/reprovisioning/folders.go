package reprovisioning

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Folders interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
}
