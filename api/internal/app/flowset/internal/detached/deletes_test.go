package detached_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/detached"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
)

func deleteFolder(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	return detached.NewDeletes(flow, finisher).Folder(ctx, structure.DeleteRequest{Space: "space", ID: "folder"})
}

func deleteThread(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	_, err := detached.NewDeletes(flow, finisher).Thread(ctx, structure.DeleteRequest{ID: "thread"})
	return err
}

func TestRegression_Deletes_GoOnAtEveryStepTheirRequestEndsAt(t *testing.T) {
	t.Run("a folder", func(t *testing.T) { requireGoesOnAtEveryStep(t, deleteFolder) })
	t.Run("a thread", func(t *testing.T) { requireGoesOnAtEveryStep(t, deleteThread) })
}

func TestDeletes_TellWhatWasDeletedAndWhatWasRefused(t *testing.T) {
	flow := &steppedFlow{leaveAt: steps, ended: make(chan []error, 2)}
	deletes := detached.NewDeletes(flow, provisioning.NewBackground(untracked))

	deleted, err := deletes.Thread(t.Context(), structure.DeleteRequest{ID: "thread"})

	require.NoError(t, err)
	assert.Equal(t, []string{"thread"}, deleted)

	flow.refuse = errRefused
	deleted, err = deletes.Thread(t.Context(), structure.DeleteRequest{ID: "thread"})

	require.ErrorIs(t, err, errRefused)
	assert.Empty(t, deleted)
}
