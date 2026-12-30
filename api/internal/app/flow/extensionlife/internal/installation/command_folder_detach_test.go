package installation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestUninstallDetachesEverySpace(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.spaces.spaces = []space.Space{{ID: "only"}}

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	assert.Equal(t, []string{
		"begin flow",
		"halt the chats of flow",
		"detach only flow",
		"sweep only flow",
		"storage flow",
		"secrets flow",
		"remove flow",
	}, setup.journal.steps)
}

func TestUninstallWithoutSpacesTouchesNoFolder(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.spaces.spaces = nil

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	assert.Equal(t, []string{"begin flow", "halt the chats of flow", "storage flow", "secrets flow", "remove flow"}, setup.journal.steps)
}
