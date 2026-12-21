package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type testCheckScheduleCase struct {
	name    string
	entries []document.ScheduleEntry
	key     string
}

func TestCheckSchedule(t *testing.T) {
	tests := []testCheckScheduleCase{
		{"none", nil, ""},
		{"valid", []document.ScheduleEntry{{ID: "poll", Every: "1m", While: "space-open"}}, ""},
		{"bad id", []document.ScheduleEntry{{ID: "a b", Every: "1m", While: "space-open"}}, "schedule[0].id"},
		{"not a duration", []document.ScheduleEntry{{ID: "poll", Every: "soon", While: "space-open"}}, "schedule[0].every"},
		{"too frequent", []document.ScheduleEntry{{ID: "poll", Every: "1ms", While: "space-open"}}, "schedule[0].every"},
		{"repeated id", []document.ScheduleEntry{{ID: "poll", Every: "1m", While: "space-open"}, {ID: "poll", Every: "2m", While: "space-open"}}, "schedule"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckScheduleCase) run(
	t *testing.T,
) {
	err := event.CheckSchedule(document.Manifest{Schedule: tt.entries})

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, tt.key)
}
