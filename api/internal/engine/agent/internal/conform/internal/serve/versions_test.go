package serve_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform/internal/serve"
)

func TestVersions_UndeclaredRangeAcceptsAny(t *testing.T) {
	versions := serve.NewVersions(shippedDescriptor(t, claude))

	require.NoError(t, versions.CheckVersion("99.0.0"))
	require.NoError(t, versions.CheckVersion(""))
}
