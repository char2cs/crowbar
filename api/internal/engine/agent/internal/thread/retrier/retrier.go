package retrier

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Retrier interface {
	Retry(
		ctx context.Context,
		id string,
	) (
		modelrecord.Record,
		error,
	)
}
