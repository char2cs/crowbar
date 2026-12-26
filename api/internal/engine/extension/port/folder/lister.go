package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Lister interface {
	List(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
	) (
		[]folder.Folder,
		error,
	)
	ByKey(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		key folder.Key,
	) (
		folder.Folder,
		bool,
		error,
	)
	ByID(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		id string,
	) (
		folder.Folder,
		bool,
		error,
	)
}
