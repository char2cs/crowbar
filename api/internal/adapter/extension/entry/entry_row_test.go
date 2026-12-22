package entry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEntryRowKeepsItsTableName(t *testing.T) {
	assert.Equal(t, "extension_entries", entryRow{}.TableName())
}
