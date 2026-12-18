package telemetry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Update struct {
	ThreadID string
	Report   *thread.AliasModelTelemetry
	Revision int64
}
