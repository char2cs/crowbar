package conversation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
)

func TestConversation_AnotherSessionsEventIsForeignUnlessNested(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	ingestfix.BindMain(t, f)
	stranger := model.CanonicalEvent{
		Kind: model.HookToolPre, SessionID: "stranger", Tool: &model.ToolEvent{ID: "t1", Name: "Bash"},
	}

	_, _, err := f.Dispatch(t, stranger)
	require.ErrorIs(t, err, deadletter.ErrForeignConversation)

	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, SessionID: "main", Message: "go"})
	spawn := model.CanonicalEvent{
		Kind: model.HookToolPost, SessionID: "main",
		Tool: &model.ToolEvent{ID: "spawn", Name: "Agent", Kind: ledger.ToolKindSubagent, SpawnsScope: "child"},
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

	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookSessionStart, SessionID: "restarted"})

	assert.Len(t, f.Turns.Started, 1)
}

func TestConversation_ASessionStartOfAnotherSessionOverTheAPIIsForeign(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	ingestfix.BindMain(t, f)

	_, _, err := f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(),
		model.CanonicalEvent{Kind: model.HookSessionStart, SessionID: "restarted"}, []byte(`{}`), model.ChannelAPI)

	require.ErrorIs(t, err, deadletter.ErrForeignConversation)
}
