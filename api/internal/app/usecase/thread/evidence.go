package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Evidence interface {
	Telemetry(
		ctx context.Context,
		threadID string,
	) (
		agent.Telemetry,
		bool,
	)
	Handoff(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	Blob(
		ctx context.Context,
		threadID string,
		ref string,
	) (
		[]byte,
		error,
	)
}
