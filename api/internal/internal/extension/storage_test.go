package extension

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtensionStorage_OpensEntriesAndBlobs(t *testing.T) {
	built := openSteps(t, testEnv(t), beforeExtension()).Layers

	ports, storage, err := extensionStorage(built)

	require.NoError(t, err)
	assert.NotNil(t, storage)
	assert.NotNil(t, ports.Entries)
	assert.NotNil(t, ports.Blobs)
}
