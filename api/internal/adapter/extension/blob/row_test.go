package blob_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
)

func TestRowKeepsItsTableName(t *testing.T) {
	assert.Equal(t, "extension_blobs", blob.Row{}.TableName())
}
