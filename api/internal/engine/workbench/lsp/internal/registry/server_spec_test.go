package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestServerSpecCarriesTheExtensionsItServes(t *testing.T) {
	spec, ok := registry.New(nil).ForFile("app.jsx")
	require.True(t, ok)
	assert.Equal(t, []string{".ts", ".tsx", ".js", ".jsx"}, spec.Extensions)
}
