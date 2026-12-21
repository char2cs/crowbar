package hookdoc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
)

func BuildTaskReport(
	tasks *descriptor.RunningTasksSpec,
	decoded map[string]any,
) *subagent.TaskReport {
	if tasks == nil {
		return nil
	}
	rows := mapvalue.Objects(decoded, descriptor.Paths(tasks.Items))
	if rows == nil {
		return nil
	}
	running := make([]string, 0, len(rows))
	for _, row := range rows {
		if id := mapfield.String(row, descriptor.Paths(tasks.ID)); id != "" {
			running = append(running, id)
		}
	}
	return &subagent.TaskReport{Running: running}
}
