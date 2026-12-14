package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyAgentProviderPreference_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyAgentProviderPreference{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "agent_provider_preferences", parsed.Table)
}
