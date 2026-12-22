package projection_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type outbox struct {
	facts []event.Fact
}

func (o *outbox) Emit(
	_ context.Context,
	_ any,
	fact event.Fact,
) error {
	o.facts = append(o.facts, fact)
	return nil
}

func TestFacts_CarryTheThreadAndItsSpace(t *testing.T) {
	rows, db := &writer{}, openDB(t)
	emitted := &outbox{}
	projecting := projection.New(rows, emitted)
	events := []asynxModels.Event[record.Record]{
		{AggregateID: "t1", EventName: "thread.created.t1", Version: 1, Aggregate: record.Record{ID: "t1", SpaceID: "s1"}},
		{AggregateID: "t1", EventName: "thread.changed.t1", Version: 2, Aggregate: record.Record{ID: "t1", SpaceID: "s1", Title: "Notes"}},
		{AggregateID: "t1", EventName: asynxModels.ForgetEventName, Version: 3, Aggregate: record.Record{ID: "t1", SpaceID: "s1", Title: "Notes"}},
	}
	for _, evt := range events {
		tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
		require.NoError(t, err)
		require.NoError(t, projecting.Project(t.Context(), nativeTx{native: tx}, evt))
		require.NoError(t, tx.Commit())
	}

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
	require.Len(t, emitted.facts, len(tests))
	for _, tc := range tests {
		t.Run(string(tc.name), func(t *testing.T) {
			fact := emitted.facts[tc.index]
			var payload record.Record
			require.NoError(t, json.Unmarshal(fact.Payload, &payload))

			assert.Equal(t, tc.id, fact.ID)
			assert.Equal(t, tc.name, fact.Name)
			assert.Equal(t, "t1", fact.Target)
			assert.Equal(t, "s1", fact.Space)
			assert.Equal(t, tc.title, payload.Title)
		})
	}
}
