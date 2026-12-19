package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Detacher interface {
	Detach(
		ctx context.Context,
		space string,
		id string,
	) (
		tree.Tree,
		error,
	)
	DetachAllOf(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
	) (
		tree.Tree,
		error,
	)
	Reattach(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		key string,
	) (
		tree.Tree,
		error,
	)
}
