package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Arranger interface {
	Move(
		ctx context.Context,
		space string,
		id string,
		parent string,
		index int,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
	Reorder(
		ctx context.Context,
		space string,
		id string,
		index int,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
}
