package persisted_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

func TestRevisionRecordTableName(t *testing.T) {
	assert.Equal(t, "extension_decoration_revisions", persisted.RevisionRecord{}.TableName())
}
