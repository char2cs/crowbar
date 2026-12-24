package persisted_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

func TestCountRecordNamesItsTable(t *testing.T) {
	assert.Equal(t, "extension_decoration_counts", persisted.CountRecord{}.TableName())
}
