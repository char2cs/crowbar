package mapping_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_MapsDescriptorDeclaredTurnStatus(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookTurnStop: {
			In: descriptor.WireRef{"turn/completed"},
			Map: descriptor.FieldMap{
				"turn_id":     descriptor.Paths("turn.id"),
				"turn_status": descriptor.Paths("turn.status"),
			},
			StatusMap: map[string]string{"completed": "completed", "cancelled": "interrupted"},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookTurnStop, []byte(`{"turn":{"id":"t1","status":"cancelled"}}`))

	require.NoError(t, err)
	assert.Equal(t, "t1", ev.TurnID)
	assert.Equal(t, "interrupted", ev.TurnStatus)
}
