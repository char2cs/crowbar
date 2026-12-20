package internal

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
)

func checkOpenRows_OpensAScopedStoreOverTheDatabase(
	t *testing.T,
	built builtStack,
) {
	rows, err := openRows[agent.ChatTelemetry](built.Adapters.Store(adapter.Agents))

	require.NoError(t, err)
	assert.NotNil(t, rows)
}
