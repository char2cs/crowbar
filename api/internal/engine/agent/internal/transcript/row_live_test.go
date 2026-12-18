package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestRowLive_AnUnrecordedDraftIsSnapshotAndSalvagedOnExit(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks,
		canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
		withTurn(delta(hook.MessageDelta, "m1", "partial words"), "pt-1"),
	)

	frames := f.ingest.Snapshot(testChat, f.state(t))
	exit, err := f.ingest.ExitRows(f.state(t), testChat, testRunner)

	require.Len(t, frames, 1)
	assert.Equal(t, "partial words", frames[0].Text)
	require.NoError(t, err)
	require.Len(t, exit, 1)
	assert.Equal(t, "partial words", bodyOf[ledger.AssistantText](t, exit[0]).Text)
}

func TestRowLive_ADraftOfAnotherRunnerIsNotSalvaged(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks,
		canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
		delta(hook.MessageDelta, "m1", "partial"),
	)

	exit, err := f.ingest.ExitRows(f.state(t), testChat, "run-2")

	require.NoError(t, err)
	assert.Empty(t, exit)
}

func TestRowLive_TheLiveDiffIsTheLastOneTheRunnerReported(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks,
		canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
		canonical.Event{Kind: hook.DiffUpdate, Delta: &canonical.MessageDelta{TurnID: "pt-1", Text: "+one"}},
		canonical.Event{Kind: hook.DiffUpdate, Delta: &canonical.MessageDelta{TurnID: "pt-1", Text: "+two"}},
	)

	assert.Equal(t, "+two", f.ingest.LiveDiff(testChat, testRunner))
	assert.Empty(t, f.ingest.LiveDiff(testChat, "run-2"))
}

func TestRowLive_ARetiredRunnerLeavesNoDraftBehind(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks,
		canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
		delta(hook.MessageDelta, "m1", "partial"),
	)

	f.ingest.Retire(t.Context(), testChat, testRunner)

	assert.Empty(t, f.ingest.Snapshot(testChat, f.state(t)))
}
