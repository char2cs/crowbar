package trigger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/trigger"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestEntryFrom(t *testing.T) {
	got := trigger.EntryFrom(manifest.ScheduleEntry{ID: "poll", Every: "1m", While: "space-open"})

	assert.Equal(t, trigger.ScheduleEntry{ID: "poll", Every: "1m", While: "space-open"}, got)
}
