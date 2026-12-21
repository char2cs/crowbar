package ingestfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/require"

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
	f.Api(t, canonical.Event{Kind: canonical.HookUserPrompt, SessionID: "main", Message: "delegate", TurnID: "pt-1"})
	f.Api(t, SpawnOn(canonical.HookToolPre, ""))
	return f
}

func (f *IngestFixture) Api(
	t *testing.T,
	ev canonical.Event,
) {
	t.Helper()
	f.DispatchOn(t, model.ChannelAPI, ev)
}

func SpawnOn(
	kind string,
	scope string,
) canonical.Event {
	ev := mapfix.SpawnCall(kind, scope)
	ev.SessionID = "main"
	return ev
}

func ChildTool(
	id string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookToolPre, SessionID: "child", Tool: &tool.Event{ID: id, Name: "Bash"},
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
			ids = append(ids, mapfix.BodyOf[session.ToolCall](t, r).ToolID)
		}
	}
	return ids
}
