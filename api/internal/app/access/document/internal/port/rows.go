package port

import (
	"context"

	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type Rows interface {
	RowPlace(
		ctx context.Context,
		folderID string,
	) (
		place folderplace.Document,
		err error,
	)
}
