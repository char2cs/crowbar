package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"

type TelemetryUpdate struct {
	ThreadID string
	Report   *thread.AliasModelTelemetry
	Revision int64
}
