package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type IconWriter interface {
	PutIcon(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		id string,
		image []byte,
	) (
		domainfolder.Tree,
		error,
	)
}
