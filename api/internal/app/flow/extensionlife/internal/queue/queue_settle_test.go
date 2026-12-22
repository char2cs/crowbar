package queue_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
)

func TestSettleReportsAFailedDiscard(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.settler.fail = errBoom
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}

	require.ErrorIs(t, setup.queue().Drain(context.Background()), errBoom)
	assert.Equal(t, []string{"install a1", "discard a1"}, setup.journal.steps)
}
