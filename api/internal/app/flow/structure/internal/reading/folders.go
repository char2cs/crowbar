package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Folders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Folder(
		ctx context.Context,
		space string,
		id string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
	Placement(
		ctx context.Context,
		space string,
		id thread.ID,
	) (
		domainfolder.Placement,
		bool,
		error,
	)
}
