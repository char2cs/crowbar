package row

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Lists interface {
	List(
		ctx context.Context,
	) (
		[]modelrecord.Record,
		error,
	)
	ListBySpace(
		ctx context.Context,
		spaceID string,
	) (
		[]modelrecord.Record,
		error,
	)
}
