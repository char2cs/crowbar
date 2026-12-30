package chatdir

import (
	"context"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Documents interface {
	RowPlace(
		ctx context.Context,
		folderID string,
	) (
		domainplace.Document,
		error,
	)
	Place(
		ctx context.Context,
		threadID string,
	) (
		domainplace.Document,
		error,
	)
}
