package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	Placement(
		ctx context.Context,
		space string,
		id thread.ID,
	) (
		at folder.Placement,
		found bool,
		err error,
	)
}
