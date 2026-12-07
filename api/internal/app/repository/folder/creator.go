package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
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
		domainfolder.Tree,
		error,
	)
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) (
		domainfolder.Tree,
		error,
	)
}
