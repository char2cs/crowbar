package run

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
)

type Queue interface {
	ReleaseQueue(
		ctx context.Context,
		threadID string,
	) error
	Retract(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		retractor.Result,
		error,
	)
	Unqueue(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		retractor.Result,
		error,
	)
}
