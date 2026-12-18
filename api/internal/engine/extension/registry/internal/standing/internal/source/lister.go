package source

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type Lister interface {
	List(
		ctx context.Context,
	) (
		[]*record.Record,
		error,
	)
}
