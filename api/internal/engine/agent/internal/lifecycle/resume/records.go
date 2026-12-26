package resume

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Records interface {
	Get(
		ctx context.Context,
		id string,
	) (
		modelrecord.Record,
		error,
	)
}
