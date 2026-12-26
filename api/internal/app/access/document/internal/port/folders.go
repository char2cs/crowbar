package port

import (
	"context"

	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Folders interface {
	Place(
		ctx context.Context,
		threadID string,
	) (
		place folderplace.Document,
		err error,
	)
}
