package deadletter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	deadletterport "github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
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
	hook := deadletter.NewIngestHook(deadletter.IngestHookDeps{
		Runners: f.runners, Agents: f.agents, Turns: f.Turns, DeadLetters: &failingCount{}, Locks: f.locks,
	})

	_, err := hook.Refusals(t.Context())

	require.ErrorContains(t, err, "refusals")
}

func TestDeadletterRefusal_ALedgerThatCannotKeepTheLetterStillRefuses(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.Err = errors.New("no descriptor")
	f.letters.failLetters = errors.New("disk full")

	_, err := f.send(t.Context(), "tool_pre")

	require.ErrorContains(t, err, "no descriptor")
	assert.Empty(t, f.letters.letters)
}

func TestDeadletterRefusal_AnUnmappableHookWhoseMarkCannotBeWrittenIsStillRefused(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.Err = errors.New("a required field is missing")
	f.Turns.Err = errors.New("ledger down")

	_, err := f.send(t.Context(), "user_prompt")

	require.Error(t, err)
	assert.Empty(t, f.Turns.marked)
	assert.Contains(t, f.reasons(), reasonUnmappable)
}

func TestDeadletterReasons_OnlyRefusalsCountAsRefusals(
	t *testing.T,
) {
	f := newHookFixture()
	for _, reason := range []string{
		reasonUnknownRun, reasonUnknownChat, reasonUnmappable, reasonNoDescriptor, reasonWriteFailed,
		reasonForeign, reasonNotRecorded, reasonSenderGone, "unclaimed_scope",
	} {
		require.NoError(t, f.letters.DeadLetter(context.Background(), deadletterport.Letter{Reason: reason}))
	}

	n, err := f.hook.Refusals(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 5, n, "a hook acknowledged is not a hook refused")
}
