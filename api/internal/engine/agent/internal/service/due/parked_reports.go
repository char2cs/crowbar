package due

import (
	"context"

	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type ParkedReports interface {
	Parked(
		ctx context.Context,
		threadID string,
		cause error,
	)
	Failing(
		ctx context.Context,
	) (
		[]string,
		error,
	)
	Restarted(
		ctx context.Context,
		threadID string,
	) error
}

func NewParkedReports(
	operations threadport.Parked,
) ParkedReports {
	return parking{operations: operations}
}
