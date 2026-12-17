package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func scheduleEntry(
	declared manifest.ScheduleEntry,
) ScheduleEntry {
	return ScheduleEntry{ID: declared.ID, Every: declared.Every, While: declared.While}
}
