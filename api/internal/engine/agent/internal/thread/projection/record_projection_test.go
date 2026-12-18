package projection_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/char2cs/asynx/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/create"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadstore "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

func TestProjection_NeedsTheWritersSQLTransaction(t *testing.T) {
	ctx := t.Context()
	records, err := threadstore.New(ctx, fixture.OpenDB(t, t.TempDir()+"/agent.db"), store.New(), store.NewSnapshots(), &fixture.Outbox{}, fixture.IgnoreParked)
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(ctx)) })

	_, err = records.Apply(ctx, create.Create{ID: fixture.ThreadID, SpaceID: fixture.SpaceID})

	require.ErrorContains(t, err, "not *sql.Tx")
	_, getErr := records.Get(ctx, fixture.ThreadID)
	assert.ErrorIs(t, getErr, fault.ErrNotFound)
}
