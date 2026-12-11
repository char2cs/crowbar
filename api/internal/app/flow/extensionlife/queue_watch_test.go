package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
)

func TestWatchDrainsOnEachChangeUntilTheChannelCloses(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.changes.signals = make(chan struct{}, 2)
	setup.files.entries = []extensionlife.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	setup.changes.signals <- struct{}{}
	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)

	require.NoError(t, setup.queue().Watch(context.Background()))

	assert.Equal(t, []string{
		"install a1",
		"discard a1",
		"install a1",
		"discard a1",
	}, setup.journal.steps)
}

func TestWatchReturnsTheDrainFailuresWhenTheChannelCloses(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.installer.installs["a1"] = errBoom
	setup.files.entries = []extensionlife.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	setup.changes.signals = make(chan struct{}, 1)
	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)

	require.ErrorIs(t, setup.queue().Watch(context.Background()), errBoom)
}

func TestWatchStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.NoError(t, setup.queue().Watch(ctx))
	assert.Empty(t, setup.journal.steps)
}
