package placement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Placer interface {
	Standing(
		ctx context.Context,
		thread thread.ID,
	) (
		at *folder.Placement,
		err error,
	)
	Place(
		ctx context.Context,
		space string,
		thread thread.ID,
		placement folder.Placement,
	) error
	Put(
		ctx context.Context,
		space string,
		thread thread.ID,
		placement folder.Placement,
	) error
	Path(
		ctx context.Context,
		folderID string,
	) (
		string,
		error,
	)
	State(
		ctx context.Context,
		folderID string,
	) (
		folder.State,
		error,
	)
}
