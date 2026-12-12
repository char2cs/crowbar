package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestOpenRows_OpensAScopedStoreOverTheDatabase(t *testing.T) {
	built := fullLayers(t)

	rows, err := openRows[domain.AgentChatTelemetry](built.adapters.Store(adapter.Agents))

	require.NoError(t, err)
	assert.NotNil(t, rows)
}
