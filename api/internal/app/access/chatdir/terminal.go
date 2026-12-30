package chatdir

import (
	"context"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Terminal interface {
	RowPlace(
		ctx context.Context,
		folderID string,
	) (
		domainplace.Terminal,
		error,
	)
	ThreadPlace(
		ctx context.Context,
		threadID string,
	) (
		domainplace.Terminal,
		error,
	)
	SpaceRoot(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
