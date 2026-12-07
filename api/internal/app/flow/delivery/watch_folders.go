package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type WatchFolders interface {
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
