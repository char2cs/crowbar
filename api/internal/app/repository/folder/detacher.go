package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Detacher interface {
	Detach(
		ctx context.Context,
		space string,
		id string,
	) (
		domainfolder.Tree,
		error,
	)
	DetachAllOf(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
	) (
		domainfolder.Tree,
		error,
	)
	Reattach(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		key string,
	) (
		domainfolder.Tree,
		error,
	)
}
