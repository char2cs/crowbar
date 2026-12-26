package watcher

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Folders interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
	IgnorePatternsOf(
		ctx context.Context,
		folderID string,
	) (
		[]string,
		error,
	)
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
