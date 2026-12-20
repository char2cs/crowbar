package hookdoc_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_APlanUpdateReadsTheWholeListSkippingTextlessRows(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookPlanUpdate: {
			In: descriptor.WireRef{"plan"},
			Steps: &descriptor.StepsSpec{
				Items: "plan", Text: "step", Status: "status", StatusMap: map[string]string{"done": "completed"},
			},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookPlanUpdate, []byte(
		`{"plan":[{"step":"a","status":"done"},{"step":"","status":"x"},{"step":"b","status":"weird"}]}`,
	))
	require.NoError(t, err)
	none, err := parse(d, descriptor.HookPlanUpdate, []byte(`{"plan":[{"step":""}]}`))
	require.NoError(t, err)

	assert.Equal(t, []plan.Step{{Text: "a", Status: "completed"}, {Text: "b", Status: "weird"}}, ev.Plan)
	assert.Nil(t, none.Plan)
}
