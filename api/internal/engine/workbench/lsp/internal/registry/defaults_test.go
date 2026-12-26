package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestDefaultGoServerRequestsSemanticTokens(t *testing.T) {
	spec, ok := registry.New(nil).ForFile("main.go")
	require.True(t, ok)
	assert.Equal(t, map[string]any{"semanticTokens": true}, spec.InitializationOptions)
}

func TestDefaultPythonServerHasNoInitializationOptions(t *testing.T) {
	spec, ok := registry.New(nil).ForFile("script.py")
	require.True(t, ok)
	assert.Nil(t, spec.InitializationOptions)
}
