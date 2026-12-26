package apiclient

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"

	"github.com/stretchr/testify/assert"
)

func TestLinkSwap_ALiveContextReplacesTheConnection(t *testing.T) {
	first, second := &apiwire.Wire{}, &apiwire.Wire{}
	held := newLink(first)

	assert.True(t, held.Swap(t.Context(), second))

	assert.Same(t, second, held.Current())
}

func TestLinkSwap_ACancelledContextKeepsTheOldConnection(t *testing.T) {
	first, second := &apiwire.Wire{}, &apiwire.Wire{}
	held := newLink(first)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	assert.False(t, held.Swap(cancelled, second))

	assert.Same(t, first, held.Current())
}
