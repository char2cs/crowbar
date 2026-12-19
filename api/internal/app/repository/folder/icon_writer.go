package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type IconWriter interface {
	PutIcon(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		id string,
		image []byte,
	) (
		tree.Tree,
		error,
	)
}
