package thread_test

import (
	"context"
	"testing"

	"github.com/char2cs/asynx/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestProjection_NeedsTheWritersSQLTransaction(t *testing.T) {
	ctx := t.Context()
	records, err := thread.NewRecordStore(ctx, openDB(t, t.TempDir()+"/agent.db"), store.New(), store.NewSnapshots(), &outbox{}, ignoreParked)
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(ctx)) })

	_, err = records.Apply(ctx, thread.RecordCreate{ID: threadID, SpaceID: spaceID})

	require.ErrorContains(t, err, "not *sql.Tx")
	_, getErr := records.Get(ctx, threadID)
	assert.ErrorIs(t, getErr, thread.ErrNotFound)
}
