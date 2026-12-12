package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ extensionlife.QueueFailures = (*registry.Registry)(nil)

func TestFailListsAQueueFailureForAnUnknownExtension(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())

	require.NoError(t, reg.Fail(t.Context(), "quill", "bad digest"))

	held, err := reg.Find(t.Context(), "quill")
	require.NoError(t, err)
	require.NotNil(t, held)
	assert.Equal(t, "queue-failed", string(held.State))
	assert.Equal(t, "bad digest", held.Reason)
}

func TestFailLeavesAnInstalledExtensionAlone(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(t.Context(), t, reg, offer("quill"))

	require.NoError(t, reg.Fail(t.Context(), "quill", "bad digest"))

	held, err := reg.Find(t.Context(), "quill")
	require.NoError(t, err)
	assert.Equal(t, "off", string(held.State))
	assert.Empty(t, held.Reason)
}
