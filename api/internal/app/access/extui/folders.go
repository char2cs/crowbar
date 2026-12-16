package extui

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Folders interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) (
		found folder.Folder,
		ok bool,
		err error,
	)
}
