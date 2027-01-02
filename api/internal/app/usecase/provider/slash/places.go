package slash

import (
	"context"

	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Places interface {
	Place(
		ctx context.Context,
		threadID string,
	) (
		place folderplace.Place,
		err error,
	)
	SpacePlace(
		ctx context.Context,
		space string,
	) (
		place folderplace.Place,
		err error,
	)
}
