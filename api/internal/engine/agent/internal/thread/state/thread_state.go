package state

import threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"

const (
	Pending = "pending"
	Ready   = "ready"
	Running = "running"
	Failed  = "failed"
)

func Of(
	record threadrecord.Record,
) string {
	if record.State == "" {
		return Ready
	}
	return record.State
}
