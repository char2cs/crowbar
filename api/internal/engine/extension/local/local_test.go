package local_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

func TestNew(t *testing.T) {
	opened := local.New(t.TempDir(), "", nil)

	assert.NotNil(t, opened)
	assert.NotNil(t, opened)
	assert.NotNil(t, opened)
}
