package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestForFileWithoutAnExtensionFindsNothing(t *testing.T) {
	_, ok := registry.New(nil).ForFile("Makefile")
	assert.False(t, ok)
}

func TestForFileFindsSpecsInsideSubdirectories(t *testing.T) {
	spec, ok := registry.New(nil).ForFile("/srv/src/app.tsx")
	require.True(t, ok)
	assert.Equal(t, []string{"--stdio"}, spec.Args)
}
