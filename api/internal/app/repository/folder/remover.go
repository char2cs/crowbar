package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Remover interface {
	Delete(
		ctx context.Context,
		space string,
		id string,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
}
