package file

import (
	"context"

	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type resolver func(
	ctx context.Context,
	id string,
) (
	place folderplace.Place,
	err error,
)
