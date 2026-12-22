package turn_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestStatus_Next(t *testing.T) {
	states := []turn.Status{turn.StatusPending, turn.StatusRunning, turn.StatusDone, turn.StatusFailed, turn.StatusInterrupted}
	allowed := map[turn.Status][]turn.Status{
		turn.StatusPending: {turn.StatusRunning},
		turn.StatusRunning: {turn.StatusDone, turn.StatusFailed, turn.StatusInterrupted},
	}
	for _, from := range states {
		for _, to := range states {
			transitions()[slices.Contains(allowed[from], to)](t, from, to)
		}
	}
}

func transitions() map[bool]func(*testing.T, turn.Status, turn.Status) {
	return map[bool]func(*testing.T, turn.Status, turn.Status){
		true:  assertAllowed,
		false: assertRefused,
	}
}

func assertAllowed(
	t *testing.T,
	from,
	to turn.Status,
) {
	t.Helper()
	got, ok := from.Next(to)
	assert.True(t, ok, "%s to %s", from, to)
	assert.Equal(t, to, got)
}

func assertRefused(
	t *testing.T,
	from,
	to turn.Status,
) {
	t.Helper()
	got, ok := from.Next(to)
	assert.False(t, ok, "%s to %s", from, to)
	assert.Equal(t, from, got, "a refused transition stays where it was")
}
