package extensionlife_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
)

func TestCancelDiscardsOnlyThatIDsUninstallRequests(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.entries = []extensionlife.QueueEntry{
		uninstallEntry("u-alpha", "alpha", releaseOne()),
		uninstallEntry("u-beta", "beta", releaseOne()),
		packageEntry("a1", "alpha", releaseOne()),
		{Path: "bad", ID: "alpha", Kind: extensionlife.QueuedUninstall, Invalid: errBoom},
	}

	canceller := extensionlife.NewCanceller(setup.files, setup.settler)
	require.NoError(t, canceller.Cancel(context.Background(), extension.ID("alpha")))

	assert.Equal(t, []string{"discard u-alpha"}, setup.journal.steps)
}

func TestCancelReportsAScanFailure(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.fail = errBoom

	canceller := extensionlife.NewCanceller(setup.files, setup.settler)
	require.ErrorIs(t, canceller.Cancel(context.Background(), "alpha"), errBoom)
}
