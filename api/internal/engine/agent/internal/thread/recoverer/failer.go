package recoverer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Failer interface {
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) (
		record.Record,
		error,
	)
}
