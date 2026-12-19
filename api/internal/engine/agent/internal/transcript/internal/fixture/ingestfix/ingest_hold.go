package ingestfix

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func ApiChild(
	t *testing.T,
) (
	f *IngestFixture,
) {
	t.Helper()
	f = NewIngestFixture(t)
	BindMain(t, f)
	f.Api(t, model.CanonicalEvent{Kind: model.HookUserPrompt, SessionID: "main", Message: "delegate", TurnID: "pt-1"})
	f.Api(t, SpawnOn(model.HookToolPre, ""))
	return f
}

func (f *IngestFixture) Api(
	t *testing.T,
	ev model.CanonicalEvent,
) {
	t.Helper()
	f.DispatchOn(t, model.ChannelAPI, ev)
}

func SpawnOn(
	kind string,
	scope string,
) model.CanonicalEvent {
	ev := mapfix.SpawnCall(kind, scope)
	ev.SessionID = "main"
	return ev
}

func ChildTool(
	id string,
) model.CanonicalEvent {
	return model.CanonicalEvent{
		Kind: model.HookToolPre, SessionID: "child", Tool: &model.ToolEvent{ID: id, Name: "Bash"},
	}
}

func (f *IngestFixture) UnclaimedCount(
	t *testing.T,
) int {
	t.Helper()
	n, err := f.Ledger.DeadLetterCount(t.Context(), "unclaimed_scope")
	require.NoError(t, err)
	return n
}

func ChildToolIDs(
	t *testing.T,
	f *IngestFixture,
) (
	ids []string,
) {
	t.Helper()
	for _, r := range f.Rows() {
		if r.Kind == ledger.KindToolCall && r.Scope == "child" {
			ids = append(ids, mapfix.BodyOf[ledger.ToolCall](t, r).ToolID)
		}
	}
	return ids
}
