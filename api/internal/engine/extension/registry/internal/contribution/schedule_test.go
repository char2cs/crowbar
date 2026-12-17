package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestSchedule(t *testing.T) {
	got, _ := read(t)

	schedule := got.Entry.Contributions.Schedule
	require.Len(t, schedule, 3)
	assert.Equal(t, contribution.ScheduleEntry{ID: "forge-poll", Every: "1m", While: "space-open"}, schedule[0])
}
