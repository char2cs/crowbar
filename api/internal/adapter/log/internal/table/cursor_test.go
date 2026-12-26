package table_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/log/internal/table"
)

func TestCursorKeepsItsTableName(t *testing.T) {
	assert.Equal(t, "log_cursors", table.Cursor{}.TableName())
}
