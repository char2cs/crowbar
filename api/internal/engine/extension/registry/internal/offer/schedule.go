package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func scheduleEntry(
	declared manifest.ScheduleEntry,
) contribution.ScheduleEntry {
	return contribution.ScheduleEntry{ID: declared.ID, Every: declared.Every, While: declared.While}
}
