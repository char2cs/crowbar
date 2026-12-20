package projection_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestFacts_CarryTheThreadAndItsSpace(t *testing.T) {
	h := fixture.Open(t)
	ctx := t.Context()
	h.Create(t, fixture.ThreadID, fixture.SpaceID)
	_, err := h.Records.Apply(ctx, command.SetTitle{ThreadID: fixture.ThreadID, Title: "Notes"})
	require.NoError(t, err)
	require.NoError(t, h.Records.Forget(ctx, fixture.ThreadID))

	tests := []struct {
		index int
		id    string
		name  event.Name
		title string
	}{
		{0, "t1/1", event.ThreadCreated, ""},
		{1, "t1/2", event.ThreadChanged, "Notes"},
		{2, "t1/3", event.ThreadDeleted, "Notes"},
	}
	require.Len(t, h.Outbox.Facts(), len(tests))
	for _, tc := range tests {
		t.Run(string(tc.name), func(t *testing.T) {
			fact := h.Outbox.Facts()[tc.index]
			var payload record.Record
			require.NoError(t, json.Unmarshal(fact.Payload, &payload))

			assert.Equal(t, tc.id, fact.ID)
			assert.Equal(t, tc.name, fact.Name)
			assert.Equal(t, fixture.ThreadID, fact.Target)
			assert.Equal(t, fixture.SpaceID, fact.Space)
			assert.Equal(t, tc.title, payload.Title)
		})
	}
}
