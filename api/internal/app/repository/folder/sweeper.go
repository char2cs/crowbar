package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Sweeper interface {
	DeleteEmptyOf(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		working threadview.Working,
	) (
		tree.Tree,
		error,
	)
}
