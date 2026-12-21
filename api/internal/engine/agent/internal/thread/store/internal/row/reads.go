package row

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Reads interface {
	Find(
		ctx context.Context,
		id string,
	) (
		modelrecord.Record,
		error,
	)
	Deleted(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
	Empty(
		ctx context.Context,
	) (
		bool,
		error,
	)
}
