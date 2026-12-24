package queue_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const patience = 5 * time.Second

type blockingInstaller struct {
	*fakeQueueInstaller
	entered chan string
	release chan struct{}
}

func (b blockingInstaller) Install(
	ctx context.Context,
	path string,
) (
	*registry.Record,
	extension.InstallResult,
	error,
) {
	b.entered <- path
	<-b.release
	return b.fakeQueueInstaller.Install(ctx, path)
}

func (b blockingInstaller) Uninstall(
	ctx context.Context,
	id extension.ID,
) error {
	return b.fakeQueueInstaller.Uninstall(ctx, id)
}

func (r *queueRig) blocking() (
	drainer queue.Drainer,
	installer blockingInstaller,
) {
	installer = blockingInstaller{
		fakeQueueInstaller: r.installer,
		entered:            make(chan string, 8),
		release:            make(chan struct{}),
	}
	drainer = queue.New(r.files, r.settler, installer, r.records, &fakeQueueFailures{journal: r.journal}, r.changes)
	return drainer, installer
}

func received[T any](
	t *testing.T,
	from <-chan T,
) (
	value T,
) {
	t.Helper()
	select {
	case value = <-from:
		return value
	case <-time.After(patience):
		t.Fatal("nothing arrived")
		return value
	}
}

func followInBackground(
	follow func(report func(error)),
) (
	failures chan error,
	done chan struct{},
) {
	failures = make(chan error, 8)
	done = make(chan struct{})
	go func() {
		defer close(done)
		follow(func(err error) { failures <- err })
	}()
	return failures, done
}

func followed(
	follow func(report func(error)),
) (
	reported []error,
) {
	follow(func(err error) { reported = append(reported, err) })
	return reported
}

func TestWatchDrainsOnEachChangeUntilTheChannelCloses(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.changes.signals = make(chan struct{}, 2)
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	setup.changes.signals <- struct{}{}
	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)

	require.Empty(t, followed(setup.queue().Open(context.Background())))

	assert.Equal(t, []string{
		"install a1",
		"discard a1",
		"install a1",
		"discard a1",
		"install a1",
		"discard a1",
	}, setup.journal.steps)
}

func TestOpenReturnsBeforeAQueuedPackageIsInstalled(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	drainer, installer := setup.blocking()

	follow := drainer.Open(context.Background())

	assert.Empty(t, installer.entered)
	close(setup.changes.signals)
	_, done := followInBackground(follow)
	assert.Equal(t, "a1", received(t, installer.entered))
	close(installer.release)
	received(t, done)
	assert.Equal(t, []string{"install a1", "discard a1"}, setup.journal.steps)
}

func TestAChangeDuringTheFirstDrainIsDrainedAfterIt(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.changes.signals = make(chan struct{}, 1)
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	drainer, installer := setup.blocking()
	_, done := followInBackground(drainer.Open(context.Background()))
	received(t, installer.entered)

	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)
	close(installer.release)

	received(t, done)
	assert.Equal(t, []string{"install a1", "discard a1", "install a1", "discard a1"}, setup.journal.steps)
}

func TestOpenReportsTheFirstDrainFailureFromFollow(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.installer.installs["a1"] = errBoom
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	failures, done := followInBackground(setup.queue().Open(ctx))

	require.ErrorIs(t, received(t, failures), errBoom)
	cancel()
	received(t, done)
	assert.Empty(t, failures)
}

func TestWatchReturnsTheDrainFailuresWhenTheChannelCloses(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.installer.installs["a1"] = errBoom
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	setup.changes.signals = make(chan struct{}, 1)
	setup.changes.signals <- struct{}{}
	close(setup.changes.signals)

	reported := followed(setup.queue().Open(context.Background()))

	require.Len(t, reported, 2)
	for _, failure := range reported {
		require.ErrorIs(t, failure, errBoom)
	}
}

func TestWatchStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.Empty(t, followed(setup.queue().Open(ctx)))
	assert.Empty(t, setup.journal.steps)
}

func TestOpenFollowsTheQueueFolder(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()

	setup.queue().Open(context.Background())

	assert.Equal(t, queueFolder, setup.changes.folder)
}

func TestAFolderThatCannotBeWatchedIsReportedAndStillDrained(t *testing.T) {
	t.Parallel()
	for name, breakRig := range map[string]func(setup *queueRig){
		"no folder": func(setup *queueRig) { setup.files.folderFail = errBoom },
		"no watch":  func(setup *queueRig) { setup.changes.fail = errBoom },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			setup := newQueueRig()
			breakRig(setup)
			setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}

			reported := followed(setup.queue().Open(context.Background()))

			require.Len(t, reported, 1)
			require.ErrorIs(t, reported[0], errBoom)
			assert.Equal(t, []string{"install a1", "discard a1"}, setup.journal.steps)
		})
	}
}
