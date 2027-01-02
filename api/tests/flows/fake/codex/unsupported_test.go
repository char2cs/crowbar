package codex_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/dispatch"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
)

func TestNewRefusesStepsWithoutAppServerWire(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "hook post", source: "steps: [{do: post, event: notification}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "terminal screen", source: "steps: [{do: screen, text: modal}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "mcp page", source: "steps: [{do: mcp, tool: browser_open, page: p}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "plan step", source: "steps: [{do: plan-step, id: t1}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "inside subagent", source: "steps: [{do: subagent, id: a, steps: [{do: post, event: x}]}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "inside repeat", source: "steps: [{do: repeat, times: 2, steps: [{do: screen, text: x}]}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "questions", source: "steps: [{do: ask, questions: [{question: q}]}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "tool questions", source: "steps: [{do: tool, name: AskUserQuestion, ask: {questions: [{question: q}]}}]\n", wantErr: dispatch.ErrUnsupportedStep},
		{name: "every supported kind", source: supportedKinds},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := fake.Parse([]byte(tc.source))
			require.NoError(t, err)
			_, err = codex.New(plan, port.SystemPacer, port.Sequence("id"), port.NewFileSessions(t.TempDir()), noTools())
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func noTools() port.Tools {
	return mcp.NewMCPClient(rpc.MCPConfig{})
}

const supportedKinds = `steps:
- {do: text, text: a}
- {do: echo}
- {do: reason, text: r}
- {do: sleep, ms: 1}
- {do: hang}
- {do: garbage, event: e}
- {do: tool, name: t}
- {do: ask, message: m}
- {do: elicit, message: m}
- {do: subagent, id: s}
- {do: plan, steps: [{text: a}]}
- {do: telemetry}
- {do: diff, text: d}
- {do: compact}
- {do: repeat, times: 1, steps: [{do: hang}]}
- {do: slow-exit, ms: 1}
- {do: lose-session}
- {do: stop}
- {do: fail}
- {do: exit}
- {do: mcp, tool: list_folders}
`
