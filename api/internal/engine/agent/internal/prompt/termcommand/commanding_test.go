package termcommand_test

import (
	"cmp"
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termcommand"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	promptport "github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
)

const (
	threadID  = "t1"
	runnerOne = "r1"
	requestA  = "11111111-1111-4111-8111-111111111111"
	session   = "pty-9"
)

var errNoDescriptor = errors.New("no descriptor")

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]modelledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]modelledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, modelledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []modelledger.Row,
) modelledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type commandTraits struct{ promptport.Traits }

func (commandTraits) PromptIsCommand(
	text string,
) bool {
	return text == "/model"
}

type commandAgents struct{ err error }

func (c commandAgents) HookAgent(
	_ context.Context,
	_ model.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{Prompts: commandTraits{}}, c.err
}

func pendingPrompts(
	t *testing.T,
	ledger *memoryLedger,
) int {
	t.Helper()
	state, err := ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	return len(state.PendingPrompts())
}

type settleCase struct {
	name        string
	text        string
	runnerID    string
	delivery    string
	agentErr    error
	noRunner    bool
	wantPending int
}

func (tc settleCase) check(
	t *testing.T,
) {
	ledger := newLedger()
	row, err := modelledger.NewRow(modelledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: requestA, Text: tc.text, Origin: prompt.OriginCrowbar,
		Delivery: cmp.Or(tc.delivery, prompt.DeliveryType), RunnerID: tc.runnerID,
	})
	require.NoError(t, err)
	_, _, err = ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
	commands := termcommand.NewCommands(func(string) (
		model.Runner,
		bool,
	) {
		return model.Runner{ID: runnerOne, CurrentChatID: threadID, TerminalSession: session}, !tc.noRunner
	}, commandAgents{err: tc.agentErr}, ledger)

	commands.Settle(t.Context(), threadID)

	assert.Equal(t, tc.wantPending, pendingPrompts(t, ledger))
}

func TestSettleOnlyThePendingCommandsOfTheRunner(t *testing.T) {
	cases := []settleCase{
		{name: "a command of this runner", text: "/model", runnerID: runnerOne},
		{name: "a command this runner is still being launched with", text: "/model", runnerID: runnerOne, delivery: prompt.DeliveryRestart, wantPending: 1},
		{name: "a plain prompt", text: "hello", runnerID: runnerOne, wantPending: 1},
		{name: "a command of another runner", text: "/model", runnerID: "r-other", wantPending: 1},
		{name: "a provider with no descriptor", text: "/model", runnerID: runnerOne, agentErr: errNoDescriptor, wantPending: 1},
		{name: "a thread with no runner", text: "/model", runnerID: runnerOne, noRunner: true, wantPending: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
