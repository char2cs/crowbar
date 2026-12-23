package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/listing"
)

type Read interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot listing.Snapshot,
		err error,
	)
	ShownFolder(
		ctx context.Context,
		space string,
		id string,
	) (
		shown listing.Folder,
		found bool,
		err error,
	)
	ShownThread(
		ctx context.Context,
		space string,
		id string,
	) (
		shown listing.Thread,
		found bool,
		err error,
	)
}
