package extensionlife_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUninstallSweepsWithNoWorkingThread(t *testing.T) {
	t.Parallel()
	setup := newRig()

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	require.NotNil(t, setup.folders.working)
	assert.False(t, setup.folders.working.IsWorking(thread.ID("thread")))
}
