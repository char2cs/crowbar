package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyOperation_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyOperation{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "operations", parsed.Table)
}
