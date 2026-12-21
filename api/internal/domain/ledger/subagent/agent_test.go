package subagent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
)

func forgottenAgent(t *testing.T) subagent.Book {
	t.Helper()
	b := fold(t,
		turnStart(t, "T1"),
		spawned(t, "", subagent.Start, "tool-1"),
		spawned(t, "A", subagent.Bound, "tool-1"),
		ended(t, "T1"),
	)
	b.Forget("T1")
	_, kept := b.Of("A")
	require.True(t, kept, "precondition: a running subagent outlives its turn's keys")
	return b
}

func endOf(
	t *testing.T,
	phase,
	status,
	result string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindSubagent, "T1", "A", subagent.Body{Phase: phase, Status: status, Result: result})
}

func TestAgent_ASubagentOfAForgottenTurnGoesOnceSettled(t *testing.T) {
	for name, end := range map[string]ledgerrow.Row{
		"stopped with its result": endOf(t, subagent.Stop, "", "found it"),
		"failed":                  endOf(t, subagent.Stop, string(subagent.Failed), ""),
		"interrupted":             endOf(t, subagent.Stop, string(subagent.Interrupted), ""),
	} {
		t.Run(name, func(t *testing.T) {
			b := forgottenAgent(t)

			b.Apply(end)

			_, kept := b.Of("A")
			assert.False(t, kept, "its turn was forgotten and nothing more will name it")
		})
	}
}

func TestAgent_AForgottenTurnsSubagentWaitsForItsHandBack(t *testing.T) {
	b := forgottenAgent(t)

	b.Apply(endOf(t, subagent.Stop, "", ""))

	a, kept := b.Of("A")
	require.True(t, kept, "its hand-back is still to come")
	assert.Equal(t, subagent.Done, a.Status)
	assert.Equal(t, "tool-1", a.SpawnToolID)

	b.Apply(endOf(t, subagent.Result, "", "found"))

	_, kept = b.Of("A")
	assert.False(t, kept, "the hand-back settled it")
}
