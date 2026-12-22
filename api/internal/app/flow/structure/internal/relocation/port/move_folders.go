package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type MoveFolders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Move(
		ctx context.Context,
		space string,
		id string,
		parent string,
		index int,
		working threadview.Working,
	) (
		tree.Tree,
		error,
	)
	Reorder(
		ctx context.Context,
		space string,
		id string,
		index int,
		working threadview.Working,
	) (
		tree.Tree,
		error,
	)
	Place(
		ctx context.Context,
		space string,
		thread thread.ID,
		at domainfolder.Placement,
		working threadview.Working,
	) error
}
