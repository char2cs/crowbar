package trigger

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func EntryFrom(
	declared manifest.ScheduleEntry,
) ScheduleEntry {
	return ScheduleEntry{ID: declared.ID, Every: declared.Every, While: declared.While}
}
