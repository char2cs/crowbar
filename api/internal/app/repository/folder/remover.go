package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Remover interface {
	Delete(
		ctx context.Context,
		space string,
		id string,
		working threadview.Working,
	) (
		tree.Tree,
		error,
	)
}
