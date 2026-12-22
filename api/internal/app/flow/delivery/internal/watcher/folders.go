package watcher

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type Folders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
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
