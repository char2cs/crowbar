package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyAgentChatTelemetry_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyAgentChatTelemetry{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "agent_chat_telemetry", parsed.Table)
}
