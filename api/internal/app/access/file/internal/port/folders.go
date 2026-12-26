package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Folders interface {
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
	IgnoreSources(
		ctx context.Context,
		space string,
	) (
		sources []ignore.Source,
		err error,
	)
}
