package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyAgentPermissionDefault_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyAgentPermissionDefault{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "agent_permission_defaults", parsed.Table)
}
