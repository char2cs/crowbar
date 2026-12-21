package ingestfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
)

func (f *IngestFixture) DispatchRaw(
	t *testing.T,
	ev canonical.Event,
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
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookToolPre,
		Tool: &tool.Event{Kind: kind, Target: target, Cwd: cwd},
	}
}
