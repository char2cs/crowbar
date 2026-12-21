package record

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Lister interface {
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
