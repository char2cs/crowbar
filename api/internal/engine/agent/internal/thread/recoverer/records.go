package recoverer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Records interface {
	List(
		ctx context.Context,
	) (
		[]record.Record,
		error,
	)
}
