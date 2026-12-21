package record

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Reader interface {
	Load(
		ctx context.Context,
		id string,
	) (
		modelrecord.Record,
		error,
	)
	Get(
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
}
