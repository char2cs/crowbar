package trigger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/trigger"
)

type testCheckScheduleCase struct {
	name    string
	entries []trigger.ScheduleEntry
	key     string
}

func TestCheckSchedule(t *testing.T) {
	tests := []testCheckScheduleCase{
		{"none", nil, ""},
		{"valid", []trigger.ScheduleEntry{{ID: "poll", Every: "1m", While: "space-open"}}, ""},
		{"valid for open threads", []trigger.ScheduleEntry{{ID: "poll", Every: "1m", While: "thread-open"}}, ""},
		{"unknown condition", []trigger.ScheduleEntry{{ID: "poll", Every: "1m", While: "always"}}, "schedule[0].while"},
		{"bad id", []trigger.ScheduleEntry{{ID: "a b", Every: "1m", While: "space-open"}}, "schedule[0].id"},
		{"not a duration", []trigger.ScheduleEntry{{ID: "poll", Every: "soon", While: "space-open"}}, "schedule[0].every"},
		{"too frequent", []trigger.ScheduleEntry{{ID: "poll", Every: "1ms", While: "space-open"}}, "schedule[0].every"},
		{"repeated id", []trigger.ScheduleEntry{{ID: "poll", Every: "1m", While: "space-open"}, {ID: "poll", Every: "2m", While: "space-open"}}, "schedule"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckScheduleCase) run(
	t *testing.T,
) {
	err := trigger.CheckSchedule(tt.entries)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, tt.key)
}
