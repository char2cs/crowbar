package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform"
)

const claude = "claude"

func shippedDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}

func TestRuntimeFactory_WiresEveryConformSurface(t *testing.T) {
	runtime, err := conform.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))

	require.NoError(t, err)
	assert.NotNil(t, runtime.Spawner)
	assert.NotNil(t, runtime.Screens)
	assert.NotNil(t, runtime.Hooks)
	assert.NotNil(t, runtime.Resumes)
	assert.NotNil(t, runtime.Argv)
	assert.NotNil(t, runtime.Serving)
	assert.NotNil(t, runtime.Versions)
}
