package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Sweeper interface {
	DeleteEmptyOf(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
}
