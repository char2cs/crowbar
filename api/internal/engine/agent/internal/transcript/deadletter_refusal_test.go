package transcript_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type failingCount struct {
	recordingLetters
}

func (failingCount) DeadLetterCount(
	context.Context,
	...string,
) (
	int,
	error,
) {
	return 0, errors.New("disk")
}

func TestDeadletterRefusal_RefusalsWrapsAFailingCount(
	t *testing.T,
) {
	f := newHookFixture()
	hook := transcript.NewIngestHook(transcript.IngestHookDeps{
		Runners: f.runners, Agents: f.agents, Turns: f.turns, DeadLetters: &failingCount{}, Locks: f.locks,
	})

	_, err := hook.Refusals(t.Context())

	require.ErrorContains(t, err, "refusals")
}

func TestDeadletterRefusal_ALedgerThatCannotKeepTheLetterStillRefuses(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.err = errors.New("no descriptor")
	f.letters.failLetters = errors.New("disk full")

	_, err := f.send(t.Context(), "tool_pre")

	require.ErrorContains(t, err, "no descriptor")
	assert.Empty(t, f.letters.letters)
}

func TestDeadletterRefusal_AnUnmappableHookWhoseMarkCannotBeWrittenIsStillRefused(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.err = errors.New("a required field is missing")
	f.turns.err = errors.New("ledger down")

	_, err := f.send(t.Context(), "user_prompt")

	require.Error(t, err)
	assert.Empty(t, f.turns.marked)
	assert.Contains(t, f.reasons(), reasonUnmappable)
}
