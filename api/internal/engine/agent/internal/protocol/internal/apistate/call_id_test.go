package apistate_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"

	"github.com/stretchr/testify/assert"
)

func TestNewCallIDIsHexAndUnique(t *testing.T) {
	first, second := apistate.NewCallID(), apistate.NewCallID()

	assert.Len(t, first, 32)
	assert.NotEqual(t, first, second)
}
