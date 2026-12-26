package subagent_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
)

func TestStatus_Next(t *testing.T) {
	states := []subagent.Status{
		subagent.Starting, subagent.Running, subagent.Done, subagent.Failed, subagent.Interrupted, subagent.Abandoned,
	}
	allowed := map[subagent.Status][]subagent.Status{
		subagent.Starting:    {subagent.Running, subagent.Failed, subagent.Abandoned, subagent.Interrupted},
		subagent.Running:     {subagent.Done, subagent.Failed, subagent.Interrupted},
		subagent.Done:        {subagent.Running},
		subagent.Failed:      {subagent.Running},
		subagent.Interrupted: {subagent.Running},
	}
	for _, from := range states {
		for _, to := range states {
			transitions()[slices.Contains(allowed[from], to)](t, from, to)
		}
	}
}

func TestStatus_Live(t *testing.T) {
	assert.True(t, subagent.Starting.Live())
	assert.True(t, subagent.Running.Live())
	for _, s := range []subagent.Status{subagent.Done, subagent.Failed, subagent.Interrupted, subagent.Abandoned} {
		assert.False(t, s.Live(), s)
	}
}

func transitions() map[bool]func(*testing.T, subagent.Status, subagent.Status) {
	return map[bool]func(*testing.T, subagent.Status, subagent.Status){
		true:  assertAllowed,
		false: assertRefused,
	}
}

func assertAllowed(
	t *testing.T,
	from,
	to subagent.Status,
) {
	t.Helper()
	got, ok := from.Next(to)
	assert.True(t, ok, "%s to %s", from, to)
	assert.Equal(t, to, got)
}

func assertRefused(
	t *testing.T,
	from,
	to subagent.Status,
) {
	t.Helper()
	got, ok := from.Next(to)
	assert.False(t, ok, "%s to %s", from, to)
	assert.Equal(t, from, got, "a refused transition stays where it was")
}
