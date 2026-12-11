package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Artifacts interface {
	Telemetry(
		id string,
	) (
		telemetry agent.Telemetry,
		found bool,
	)
	Handoff(
		ctx context.Context,
		id string,
	) (
		handoff string,
		err error,
	)
	Blob(
		ctx context.Context,
		id string,
		ref string,
	) (
		data []byte,
		err error,
	)
}
