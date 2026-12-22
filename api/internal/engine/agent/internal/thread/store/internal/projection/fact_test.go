package projection_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	projecting := projection.New(rows, emitted, folders{at: map[thread.ID]string{"t1": "f1"}})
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

func TestFacts_ADeletedThreadNamesItsCreatorAndFolder(t *testing.T) {
	tests := []struct {
		name string
		at   map[thread.ID]string
		made string
		want string
	}{
		{
			name: "placed and made by an extension",
			at:   map[thread.ID]string{"t1": "f1"},
			made: "git",
			want: `{"createdBy":"git","folderId":"f1"}`,
		},
		{name: "not placed and made by the user", want: `{}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, emitted := openDB(t), &outbox{}
			tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
			require.NoError(t, err)
			projecting := projection.New(&writer{}, emitted, folders{at: tc.at})

			require.NoError(t, projecting.Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
				AggregateID: "t1",
				EventName:   asynxModels.ForgetEventName,
				Version:     2,
				Aggregate:   record.Record{ID: "t1", SpaceID: "s1", CreatedBy: tc.made},
			}))
			require.NoError(t, tx.Commit())

			require.Len(t, emitted.facts, 1)
			assert.JSONEq(t, tc.want, addressOf(t, emitted.facts[0]))
		})
	}
}

func addressOf(
	t *testing.T,
	fact event.Fact,
) string {
	t.Helper()
	var payload map[string]any
	require.NoError(t, json.Unmarshal(fact.Payload, &payload))
	maps.DeleteFunc(payload, func(
		key string,
		_ any,
	) bool {
		return key != "createdBy" && key != "folderId"
	})
	encoded, err := json.Marshal(payload)
	require.NoError(t, err)
	return string(encoded)
}
