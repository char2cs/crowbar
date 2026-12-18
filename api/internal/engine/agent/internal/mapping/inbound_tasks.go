package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
)

func buildTaskReport(
	tasks *descriptor.RunningTasksSpec,
	decoded map[string]any,
) *subagent.TaskReport {
	if tasks == nil {
		return nil
	}
	rows := Objects(decoded, descriptor.Paths(tasks.Items))
	if rows == nil {
		return nil
	}
	running := make([]string, 0, len(rows))
	for _, row := range rows {
		if id := String(row, descriptor.Paths(tasks.ID)); id != "" {
			running = append(running, id)
		}
	}
	return &subagent.TaskReport{Running: running}
}
