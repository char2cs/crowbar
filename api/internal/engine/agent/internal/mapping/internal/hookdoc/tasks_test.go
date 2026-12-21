package hookdoc_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_TellsAReportOfNothingRunningFromNoReport(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"session_id": "sid"}})
	event := d.Events[descriptor.HookTurnStop]
	event.RunningTasks = &descriptor.RunningTasksSpec{Items: "tasks", ID: "id"}
	d.Events[descriptor.HookTurnStop] = event

	for payload, want := range map[string]*subagent.TaskReport{
		`{"tasks":[{"id":"a"},{"kind":"nameless"},{"id":"b"}]}`: {Running: []string{"a", "b"}},
		`{"tasks":[]}`: {Running: []string{}},
		`{}`:           nil,
	} {
		ev, err := parse(d, descriptor.HookTurnStop, []byte(payload))

		require.NoError(t, err)
		assert.Equal(t, want, ev.Tasks, payload)
	}
}
