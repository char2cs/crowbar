package mapping_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_BuildsAPlanStepWithItsStatusInCrowbarsWords(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookPlanStep: {
			In: descriptor.WireRef{"step"}, StatusMap: map[string]string{"running": "in_progress"},
			Map: fieldMap(map[string]string{
				"scope_id": "scope", "step_id": "id", "text": "title", "detail": "note", "status": "state",
			}),
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookPlanStep, []byte(`{"scope":"sub-1","id":"2","title":"Write","note":"n","state":"running"}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Step)
	assert.Equal(t, "2", ev.Step.StepID)
	assert.Equal(t, "Write", ev.Step.Text)
	assert.Equal(t, "n", ev.Step.Detail)
	assert.Equal(t, "in_progress", ev.Step.Status)
	require.NotNil(t, ev.Subagent)
	assert.Equal(t, "sub-1", ev.Subagent.ID, "a step run under a scope belongs to that subagent")
}
