package conversation_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

func TestState_Next(t *testing.T) {
	states := []conversation.State{conversation.Unbound, conversation.Bound, conversation.Lost}
	allowed := map[conversation.State][]conversation.State{
		conversation.Unbound: {conversation.Bound},
		conversation.Bound:   {conversation.Lost, conversation.Bound},
		conversation.Lost:    {conversation.Bound},
	}
	for _, from := range states {
		for _, to := range states {
			transitions()[slices.Contains(allowed[from], to)](t, from, to)
		}
	}
}

func transitions() map[bool]func(*testing.T, conversation.State, conversation.State) {
	return map[bool]func(*testing.T, conversation.State, conversation.State){
		true:  assertAllowed,
		false: assertRefused,
	}
}

func assertAllowed(
	t *testing.T,
	from,
	to conversation.State,
) {
	t.Helper()
	got, ok := from.Next(to)
	assert.True(t, ok, "%s to %s", from, to)
	assert.Equal(t, to, got)
}

func assertRefused(
	t *testing.T,
	from,
	to conversation.State,
) {
	t.Helper()
	got, ok := from.Next(to)
	assert.False(t, ok, "%s to %s", from, to)
	assert.Equal(t, from, got, "a refused transition stays where it was")
}
