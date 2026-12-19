package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Creator interface {
	Create(
		ctx context.Context,
		space string,
		id string,
		parent string,
		label string,
		index int,
	) (
		tree.Tree,
		error,
	)
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) (
		tree.Tree,
		error,
	)
}
