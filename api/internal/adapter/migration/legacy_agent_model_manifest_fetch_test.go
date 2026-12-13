package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyAgentModelManifestFetch_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyAgentModelManifestFetch{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "agent_model_manifest_fetches", parsed.Table)
}
