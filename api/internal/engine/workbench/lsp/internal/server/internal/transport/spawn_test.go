package transport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/transport"
)

func TestCommand_FailsWhenTheBinaryIsMissing(t *testing.T) {
	spawn := transport.Command("crowbar-no-such-lsp-binary-xyz", nil, t.TempDir(), func() {})

	conn, err := spawn(t.Context())

	require.Error(t, err)
	assert.Nil(t, conn)
	assert.Contains(t, err.Error(), "process: lookup crowbar-no-such-lsp-binary-xyz")
}
