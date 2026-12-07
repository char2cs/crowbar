package store_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestProject_FactCarriesTheFolderAndAStableID(t *testing.T) {
	f := open(t)
	created := userFolder(t, "first")
	require.NoError(t, f.project(t, store.NewAggregate(testSpace), aggregateOf(t, created), 4))

	var decoded struct {
		ID      string
		Name    string
		Target  string
		Space   string
		Payload store.FolderRecord
	}
	facts := f.facts(t)
	require.Len(t, facts, 1)
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &decoded))

	assert.Equal(t, "space-1/4/first", decoded.ID)
	assert.Equal(t, "folder.created", decoded.Name)
	assert.Equal(t, "first", decoded.Target)
	assert.Equal(t, testSpace, decoded.Space)
	assert.Equal(t, store.FolderRecordOf(created).Label, decoded.Payload.Label)
}

func TestProject_DeletedFactCarriesTheLastKnownFolder(t *testing.T) {
	f := open(t)
	gone := userFolder(t, "gone")
	require.NoError(t, f.project(t, aggregateOf(t, gone), store.NewAggregate(testSpace), 5))

	var decoded struct {
		Payload store.FolderRecord
	}
	facts := f.facts(t)
	require.Len(t, facts, 1)
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &decoded))

	assert.Equal(t, "gone", decoded.Payload.ID)
}
