package frame_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"

	"github.com/stretchr/testify/assert"
)

func TestNewCallIDIsHexAndUnique(t *testing.T) {
	first, second := frame.NewCallID(), frame.NewCallID()

	assert.Len(t, first, 32)
	assert.NotEqual(t, first, second)
}
