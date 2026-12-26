package handoff

import (
	"context"
)

type Handoff interface {
	AssembleHandoff(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	ThreadContext(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
