package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func bindMain(
	t *testing.T,
	f *ingestFixture,
) {
	t.Helper()
	bound, err := ledger.Announce(f.state(t), testProvider, "main", "", "", nil)
	require.NoError(t, err)
	_, _, err = f.ledger.Append(t.Context(), testChat, bound...)
	require.NoError(t, err)
}

func TestConversation_AnotherSessionsEventIsForeignUnlessNested(
	t *testing.T,
) {
	f := newIngestFixture(t)
	bindMain(t, f)
	stranger := canonical.Event{
		Kind: hook.ToolPre, SessionID: "stranger", Tool: &tool.Event{ID: "t1", Name: "Bash"},
	}

	_, _, err := f.dispatch(t, stranger)
	require.ErrorIs(t, err, transcript.ErrForeignConversation)

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, SessionID: "main", Message: "go"})
	spawn := canonical.Event{
		Kind: hook.ToolPost, SessionID: "main",
		Tool: &tool.Event{ID: "spawn", Name: "Agent", Kind: ledger.ToolKindSubagent, SpawnsScope: "child"},
	}
	f.dispatchOn(t, session.ChannelHooks, spawn)
	nested := stranger
	nested.SessionID = "child"
	f.dispatchOn(t, session.ChannelHooks, nested)

	assert.Equal(t, "child", f.rows()[len(f.rows())-1].Scope)
}

func TestConversation_ASessionStartOfAnotherSessionIsNotForeignOutsideTheAPI(
	t *testing.T,
) {
	f := newIngestFixture(t)
	bindMain(t, f)

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.SessionStart, SessionID: "restarted"})

	assert.Len(t, f.turns.started, 1)
}

func TestConversation_ASessionStartOfAnotherSessionOverTheAPIIsForeign(
	t *testing.T,
) {
	f := newIngestFixture(t)
	bindMain(t, f)

	_, _, err := f.ingest.Dispatch(t.Context(), f.runner, f.agent.bundle(),
		canonical.Event{Kind: hook.SessionStart, SessionID: "restarted"}, []byte(`{}`), session.ChannelAPI)

	require.ErrorIs(t, err, transcript.ErrForeignConversation)
}
