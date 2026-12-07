package thread_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestFacts_CarryTheThreadAndItsSpace(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.create(t, threadID, spaceID)
	_, err := h.records.Apply(ctx, thread.RecordSetTitle{ThreadID: threadID, Title: "Notes"})
	require.NoError(t, err)
	require.NoError(t, h.records.Forget(ctx, threadID))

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
	require.Len(t, h.outbox.facts, len(tests))
	for _, tc := range tests {
		t.Run(string(tc.name), func(t *testing.T) {
			fact := h.outbox.facts[tc.index]
			var payload thread.Record
			require.NoError(t, json.Unmarshal(fact.Payload, &payload))

			assert.Equal(t, tc.id, fact.ID)
			assert.Equal(t, tc.name, fact.Name)
			assert.Equal(t, threadID, fact.Target)
			assert.Equal(t, spaceID, fact.Space)
			assert.Equal(t, tc.title, payload.Title)
		})
	}
}
