package ledger_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func TestProject_FactCarriesTheFolderAndAStableID(t *testing.T) {
	f := spy.Open(t)
	created := spy.UserFolder(t, "first")
	require.NoError(t, f.Project(t, ledger.NewAggregate(spy.TestSpace), spy.AggregateOf(t, created), 4))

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
	assert.Equal(t, spy.TestSpace, decoded.Space)
	assert.Equal(t, record.FolderRecordOf(created).Label, decoded.Payload.Label)
}

func TestProject_DeletedFactCarriesTheLastKnownFolder(t *testing.T) {
	f := spy.Open(t)
	gone := spy.UserFolder(t, "gone")
	require.NoError(t, f.Project(t, spy.AggregateOf(t, gone), ledger.NewAggregate(spy.TestSpace), 5))

	var decoded struct {
		Payload record.FolderRecord
	}
	facts := f.Facts(t)
	require.Len(t, facts, 1)
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &decoded))

	assert.Equal(t, "gone", decoded.Payload.ID)
}
