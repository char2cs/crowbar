package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Ignore interface {
	SetIgnorePatterns(
		ctx context.Context,
		cmd IgnoreSet,
	) (
		domainfolder.Tree,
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
