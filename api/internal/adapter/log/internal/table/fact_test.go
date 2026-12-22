package table_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/log/internal/table"
)

func TestFactKeepsItsTableName(t *testing.T) {
	assert.Equal(t, "log_facts", table.Fact{}.TableName())
}
