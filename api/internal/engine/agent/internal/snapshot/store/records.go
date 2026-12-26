package store

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Records interface {
	Get(
		ctx context.Context,
		threadID string,
	) (
		record.Record,
		error,
	)
}
