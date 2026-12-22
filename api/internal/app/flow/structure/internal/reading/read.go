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
}
