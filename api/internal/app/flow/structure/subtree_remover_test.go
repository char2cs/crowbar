package structure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestNewSubtreeRemover(t *testing.T) {
	assert.NotNil(t, structure.NewSubtreeRemover(nil, nil, nil, nil))
}
