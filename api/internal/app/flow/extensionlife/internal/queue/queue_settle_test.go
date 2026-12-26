package queue_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestSettleReportsAFailedDiscard(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.settler.fail = errBoom
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}

	require.ErrorIs(t, setup.queue().Drain(context.Background()), errBoom)
	assert.Equal(t, []string{"install a1", "discard a1"}, setup.journal.steps)
}

type interruptedInstaller struct {
	quit context.CancelFunc
}

func (i interruptedInstaller) Install(
	ctx context.Context,
	_ string,
) (
	*registry.Record,
	extension.InstallResult,
	error,
) {
	i.quit()
	return nil, "", ctx.Err()
}

func (i interruptedInstaller) Uninstall(
	ctx context.Context,
	_ extension.ID,
) error {
	i.quit()
	return ctx.Err()
}

func TestSettleLeavesAnEntryQueuedWhenTheDaemonQuits(t *testing.T) {
	t.Parallel()
	current := &registry.Record{Current: releaseOne(), Desired: entry.DesiredDisabled}
	tests := []struct {
		name string
		item entry.QueueEntry
	}{
		{"install", packageEntry("a1", "alpha", releaseOne())},
		{"uninstall", uninstallEntry("u1", "beta", releaseOne())},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setup := newQueueRig()
			setup.files.entries = []entry.QueueEntry{tc.item}
			setup.records.held["beta"] = current
			ctx, quit := context.WithCancel(t.Context())
			drainer := queue.New(setup.files, setup.settler, interruptedInstaller{quit: quit}, setup.records,
				&fakeQueueFailures{journal: setup.journal}, setup.changes)

			err := drainer.Drain(ctx)

			require.ErrorIs(t, err, context.Canceled)
			assert.Empty(t, setup.journal.steps)
		})
	}
}
