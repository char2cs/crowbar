package migration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestLegacyTerminalSession_StoredTable(t *testing.T) {
	parsed, err := schema.Parse(legacyTerminalSession{}, &sync.Map{}, schema.NamingStrategy{})

	require.NoError(t, err)
	assert.Equal(t, "terminal_sessions", parsed.Table)
}
