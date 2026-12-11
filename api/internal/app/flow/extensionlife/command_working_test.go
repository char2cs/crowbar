package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestUninstallSweepsWithNoWorkingThread(t *testing.T) {
	t.Parallel()
	setup := newRig()

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	require.NotNil(t, setup.folders.working)
	assert.False(t, setup.folders.working.IsWorking(domain.ThreadID("thread")))
}
