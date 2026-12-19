package ingestfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func (f *IngestFixture) DispatchRaw(
	t *testing.T,
	ev model.CanonicalEvent,
	raw []byte,
	channel model.Channel,
) (
	[]byte,
	string,
	error,
) {
	t.Helper()
	return f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ev, raw, channel)
}

func ToolPre(
	kind string,
	target string,
	cwd string,
) model.CanonicalEvent {
	return model.CanonicalEvent{
		Kind: model.HookToolPre,
		Tool: &model.ToolEvent{Kind: kind, Target: target, Cwd: cwd},
	}
}
