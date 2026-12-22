package ledger_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestProject_FactCarriesTheFolderAndAStableID(t *testing.T) {
	f := Open(t)
	created := UserFolder(t, "first")
	require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), AggregateOf(t, created), 4))

	var decoded struct {
		ID      string
		Name    string
		Target  string
		Space   string
		Payload record.FolderRecord
	}
	facts := f.Facts(t)
	require.Len(t, facts, 1)
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &decoded))

	assert.Equal(t, "space-1/4/first", decoded.ID)
	assert.Equal(t, "folder.created", decoded.Name)
	assert.Equal(t, "first", decoded.Target)
	assert.Equal(t, TestSpace, decoded.Space)
	assert.Equal(t, record.FolderRecordOf(created).Label, decoded.Payload.Label)
}

func TestProject_DeletedFactCarriesTheLastKnownFolder(t *testing.T) {
	f := Open(t)
	gone := UserFolder(t, "gone")
	require.NoError(t, f.Project(t, AggregateOf(t, gone), ledger.NewAggregate(TestSpace), 5))

	var decoded struct {
		Payload record.FolderRecord
	}
	facts := f.Facts(t)
	require.Len(t, facts, 1)
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &decoded))

	assert.Equal(t, "gone", decoded.Payload.ID)
}

func TestAppendFacts_TheFactBytes(t *testing.T) {
	tests := []factBytesCase{
		{name: "in a space", space: TestSpace, want: `{"id":"space-1/4/first","name":"folder.created","target":"first","space":"space-1","payload":{"id":"first","space":"","parent":"","order":0,"owner":"","ownerKey":"","path":"","icon":"","titleFrom":"","font":"","label":"","subtext":"","view":"","stateKind":"","stateOperation":"","stateReason":"","detached":false,"rev":0,"forThread":""}}`},
		{name: "an empty space is still written", want: `{"id":"/4/first","name":"folder.created","target":"first","space":"","payload":{"id":"first","space":"","parent":"","order":0,"owner":"","ownerKey":"","path":"","icon":"","titleFrom":"","font":"","label":"","subtext":"","view":"","stateKind":"","stateOperation":"","stateReason":"","detached":false,"rev":0,"forThread":""}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type factBytesCase struct {
	name  string
	space string
	want  string
}

func (c factBytesCase) check(t *testing.T) {
	f := Open(t)
	ctx := context.Background()
	change := ledger.FolderChange{Name: event.FolderCreated, Record: record.FolderRecord{ID: "first"}}

	require.NoError(t, f.Events.Atomically(ctx, func(tx models.Tx) error {
		return ledger.AppendFacts(ctx, tx, c.space, 4, []ledger.FolderChange{change})
	}))

	assert.Equal(t, []string{c.want}, f.Facts(t))
}
