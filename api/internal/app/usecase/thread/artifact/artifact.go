package artifact

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/telemetryview"
)

type Artifact interface {
	Telemetry(
		ctx context.Context,
		id string,
	) (
		telemetry telemetryview.View,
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
