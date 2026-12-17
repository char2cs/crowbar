package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func checkOpenRows_OpensAScopedStoreOverTheDatabase(
	t *testing.T,
	built layers,
) {

	rows, err := openRows[domain.AgentChatTelemetry](built.adapters.Store(adapter.Agents))

	require.NoError(t, err)
	assert.NotNil(t, rows)
}
