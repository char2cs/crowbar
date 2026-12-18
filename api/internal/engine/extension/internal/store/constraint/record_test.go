package constraint_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

func TestRecord_TableName(t *testing.T) {
	assert.Equal(t, "extension_constraints", constraint.Record{}.TableName())
}
