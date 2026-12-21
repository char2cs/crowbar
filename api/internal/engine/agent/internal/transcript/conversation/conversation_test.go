package conversation_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
)

func TestConversation_AnotherSessionsEventIsForeignUnlessNested(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	ingestfix.BindMain(t, f)
	stranger := canonical.Event{
		Kind: canonical.HookToolPre, SessionID: "stranger", Tool: &tool.Event{ID: "t1", Name: "Bash"},
	}

	_, _, err := f.Dispatch(t, stranger)
	require.ErrorIs(t, err, deadletter.ErrForeignConversation)

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, SessionID: "main", Message: "go"})
	spawn := canonical.Event{
		Kind: canonical.HookToolPost, SessionID: "main",
		Tool: &tool.Event{ID: "spawn", Name: "Agent", Kind: ledger.ToolKindSubagent, SpawnsScope: "child"},
	}
	f.DispatchOn(t, model.ChannelHooks, spawn)
	nested := stranger
	nested.SessionID = "child"
	f.DispatchOn(t, model.ChannelHooks, nested)

	assert.Equal(t, "child", f.Rows()[len(f.Rows())-1].Scope)
}

func TestConversation_ASessionStartOfAnotherSessionIsNotForeignOutsideTheAPI(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	ingestfix.BindMain(t, f)

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookSessionStart, SessionID: "restarted"})

	assert.Len(t, f.Turns.Started, 1)
}

func TestConversation_ASessionStartOfAnotherSessionOverTheAPIIsForeign(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	ingestfix.BindMain(t, f)

	_, _, err := f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(),
		canonical.Event{Kind: canonical.HookSessionStart, SessionID: "restarted"}, []byte(`{}`), model.ChannelAPI)

	require.ErrorIs(t, err, deadletter.ErrForeignConversation)
}
