package chatdir

import (
	"context"

	domainignore "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Folders interface {
	Place(
		ctx context.Context,
		threadID string,
	) (
		domainplace.Place,
		error,
	)
	SpacePlace(
		ctx context.Context,
		space string,
	) (
		domainplace.Place,
		error,
	)
	IgnoreSources(
		ctx context.Context,
		space string,
	) (
		[]domainignore.Source,
		error,
	)
}
