package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyProject_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyProject{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "projects", parsed.Table)
}
