package chatdir

import (
	"context"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Documents interface {
	Place(
		ctx context.Context,
		threadID string,
	) (
		domainplace.Document,
		error,
	)
}
