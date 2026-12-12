package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Placement interface {
	Place(
		ctx context.Context,
		space string,
		thread domain.ThreadID,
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
