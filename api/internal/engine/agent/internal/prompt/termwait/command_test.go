package termwait_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type commandTraits struct{ port.PromptTraits }

func (commandTraits) PromptIsCommand(
	text string,
) bool {
	return text == "/model"
}

type commandAgents struct{ err error }

func (c commandAgents) HookAgent(
	_ context.Context,
	_ modelsession.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{Prompts: commandTraits{}}, c.err
}

func (w *termWorld) pendingPrompts() int {
	w.t.Helper()
	state, err := w.ledger.State(w.t.Context(), threadID)
	require.NoError(w.t, err)
	return len(state.PendingPrompts())
}

type settleCase struct {
	name        string
	text        string
	runnerID    string
	agentErr    error
	noRunner    bool
	wantPending int
}

func (tc settleCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	w.append(ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: tc.text, Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: tc.runnerID,
	})
	live := table.NewTable[struct{}]()
	if !tc.noRunner {
		require.NoError(t, live.Add(w.runner(termSession)))
	}
	commands := termwait.NewCommands(live, commandAgents{err: tc.agentErr}, w.ledger)

	commands.Settle(t.Context(), threadID)

	assert.Equal(t, tc.wantPending, w.pendingPrompts())
}

func TestTermwaitCommandsSettleOnlyThePendingCommandsOfTheRunner(t *testing.T) {
	cases := []settleCase{
		{name: "a command of this runner", text: "/model", runnerID: runnerOne},
		{name: "a plain prompt", text: "hello", runnerID: runnerOne, wantPending: 1},
		{name: "a command of another runner", text: "/model", runnerID: "r-other", wantPending: 1},
		{name: "a provider with no descriptor", text: "/model", runnerID: runnerOne, agentErr: errTyping, wantPending: 1},
		{name: "a thread with no runner", text: "/model", runnerID: runnerOne, noRunner: true, wantPending: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
