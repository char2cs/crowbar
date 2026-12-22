package queue_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
)

func TestWatchDrainsOnEachChangeUntilTheChannelCloses(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.changes.signals = make(chan struct{}, 2)
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	setup.changes.signals <- struct{}{}
	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)

	require.NoError(t, setup.queue().Open(context.Background())())

	assert.Equal(t, []string{
		"install a1",
		"discard a1",
		"install a1",
		"discard a1",
		"install a1",
		"discard a1",
	}, setup.journal.steps)
}

func TestOpenInstallsAQueuedPackageBeforeReturning(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}

	setup.queue().Open(context.Background())

	assert.Equal(t, []string{"install a1", "discard a1"}, setup.journal.steps)
}

func TestOpenReportsTheFirstDrainFailureFromFollow(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.installer.installs["a1"] = errBoom
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	close(setup.changes.signals)

	require.ErrorIs(t, setup.queue().Open(context.Background())(), errBoom)
}

func TestWatchReturnsTheDrainFailuresWhenTheChannelCloses(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	setup.changes.signals = make(chan struct{}, 1)
	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)
	follow := setup.queue().Open(context.Background())
	setup.installer.installs["a1"] = errBoom

	require.ErrorIs(t, follow(), errBoom)
}

func TestWatchStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.NoError(t, setup.queue().Open(ctx)())
	assert.Empty(t, setup.journal.steps)
}
