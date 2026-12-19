package artifact

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Artifacts interface {
	Telemetry(
		ctx context.Context,
		id string,
	) (
		telemetry model.ThreadTelemetryView,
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
