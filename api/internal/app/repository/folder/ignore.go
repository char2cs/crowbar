package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Ignore interface {
	SetIgnorePatterns(
		ctx context.Context,
		cmd IgnoreSet,
	) (
		tree.Tree,
		error,
	)
	IgnorePatterns(
		ctx context.Context,
		space string,
	) (
		map[string][]string,
		error,
	)
}
