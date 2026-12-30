package store_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
)

func TestRecords_ReopeningKeepsTheRowsAndHealsAnEmptyReadModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.db")
	first := openAt(t, path)
	first.Create(t, threadID, spaceID)
	_, err := first.DB.ExecContext(t.Context(), "DELETE FROM thread_records")
	require.NoError(t, err)
	require.NoError(t, first.Records.Shutdown(t.Context()))

	second := openAt(t, path)

	got, err := second.Records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, spaceID, got.SpaceID)
	assert.Empty(t, second.Outbox.names(), "healing re-announces nothing")
}

func TestNew_KeepsFewIdleGoroutines(t *testing.T) {
	before := runtime.NumGoroutine()

	open(t)

	assert.Less(t, runtime.NumGoroutine()-before, 50)
}

func TestRecords_TheFlowAndTheTitleSurviveAReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.db")
	first := openAt(t, path)
	flow := threadflow.Ref{Extension: "tracker", ID: "new-report"}
	_, err := first.Records.Apply(t.Context(), creation.Create{
		ID: threadID, SpaceID: spaceID, Flow: flow, Title: "Release 1.2", Now: createdAt(),
	})
	require.NoError(t, err)
	_, err = first.DB.ExecContext(t.Context(), "DELETE FROM thread_records")
	require.NoError(t, err)
	require.NoError(t, first.Records.Shutdown(t.Context()))

	got, err := openAt(t, path).Records.Get(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, flow, got.Flow)
	assert.Equal(t, "Release 1.2", got.Title)
	assert.True(t, got.TitleLocked)
}
