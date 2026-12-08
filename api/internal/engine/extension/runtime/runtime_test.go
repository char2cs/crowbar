package runtime_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestAllowedWASIImports(t *testing.T) {
	names := runtime.AllowedWASIImports()
	require.NotEmpty(t, names)
	for _, name := range names {
		require.True(t, strings.HasPrefix(name, "wasi:"), name)
	}
}
