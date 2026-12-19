package icon

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type IconFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot folder.Snapshot,
		err error,
	)
	Icon(
		ctx context.Context,
		space string,
		id string,
	) (
		image []byte,
		err error,
	)
}
