package quiet_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

const threadID = "t1"

type step struct {
	kind  ledgerrow.Kind
	turn  string
	scope string
	body  any
	at    int
}

type world struct {
	record  record.Record
	steps   []step
	asked   terminal.Wait
	owed    bool
	sending bool
	limits  []modeltelemetry.RateLimitWindow
}

func (w world) State(
	t *testing.T,
) ledger.State {
	t.Helper()
	rows := make([]ledgerrow.Row, 0, len(w.steps))
	for i, s := range w.steps {
		r, err := ledgerrow.NewRow(s.kind, s.turn, s.scope, s.body)
		require.NoError(t, err)
		r.Seq, r.At = int64(i+1), time.Unix(int64(i+1+s.at), 0).UTC()
		rows = append(rows, r)
	}
	return ledger.Fold(threadID, rows)
}

type reading struct {
	state ledger.State
	rec   record.Record
	err   error
}

func (r reading) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	return r.state, r.err
}

func (r reading) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return r.rec, r.err
}

func (w world) asking(
	string,
) terminal.Wait {
	return w.asked
}

func (w world) owing(
	context.Context,
	string,
) bool {
	return w.owed
}

func (w world) onItsWay(
	string,
) bool {
	return w.sending
}

func (w world) telemetry(
	string,
) (
	modeltelemetry.Telemetry,
	bool,
) {
	return modeltelemetry.Telemetry{RateLimits: w.limits}, true
}

func judge(
	t *testing.T,
	w world,
) quiet.Judge {
	t.Helper()
	read := reading{state: w.State(t), rec: w.record}
	return quiet.New(quiet.Deps{
		Ledger:    read,
		Records:   read,
		Asked:     w.asking,
		Owed:      w.owing,
		Sending:   w.onItsWay,
		Telemetry: w.telemetry,
	})
}

func sent() step {
	return step{kind: ledgerrow.KindUserMessage, turn: "T1", body: ledgerprompt.UserMessage{
		RequestID: "r1", Text: "go", Origin: ledgerprompt.OriginCrowbar, RunnerID: "run-1",
	}}
}

func began() step {
	return step{kind: ledgerrow.KindTurnStarted, turn: "T1", body: turn.Started{RunnerID: "run-1", RequestID: "r1"}}
}

func ended(
	status turn.Status,
	reason string,
) step {
	return step{kind: ledgerrow.KindTurnEnded, turn: "T1", body: turn.Ended{Status: string(status), Reason: reason}}
}

func failed(
	body turn.Failed,
) step {
	return step{kind: ledgerrow.KindTurnFailed, turn: "T1", body: body}
}

func gone(
	reason string,
	code int,
) step {
	return step{kind: ledgerrow.KindRunnerExited, body: runner.Exited{RunnerID: "run-1", Reason: reason, ExitCode: code}}
}

func running() step {
	return step{kind: ledgerrow.KindRunnerStarted, body: runner.Started{RunnerID: "run-1"}}
}

func helper() step {
	return step{kind: ledgerrow.KindSubagent, turn: "T1", scope: "a1", body: ledgersubagent.Body{Phase: ledgersubagent.Start}}
}

func command() step {
	return step{kind: ledgerrow.KindShell, turn: "T1", body: ledgershell.Body{Phase: ledgershell.Start, ShellID: "sh-1"}}
}

func ready() record.Record {
	return record.Record{ID: threadID, State: record.StateReady, Prompt: "go"}
}

func done() []step {
	return []step{running(), sent(), began(), ended(turn.StatusDone, "")}
}

func after(
	steps ...step,
) []step {
	return append([]step{running(), sent(), began()}, steps...)
}

func TestJudgeOf_SaysWhatKeepsAChatBusy(t *testing.T) {
	asking := step{kind: ledgerrow.KindAsk, turn: "T1", body: ledgerask.Ask{AskID: "q1", Kind: "tool_permission", ToolName: "Bash"}}
	tests := []struct {
		name  string
		world world
		state background.State
		asks  string
	}{
		{name: "a running turn", world: world{record: ready(), steps: after()}, state: background.StateWorking},
		{name: "a helper after its turn", world: world{record: ready(), steps: after(helper(), ended(turn.StatusDone, ""))}, state: background.StateWorking},
		{name: "a command after its turn", world: world{record: ready(), steps: after(command(), ended(turn.StatusDone, ""))}, state: background.StateWorking},
		{name: "a message not yet taken", world: world{record: ready(), steps: []step{running(), sent()}}, state: background.StateWorking},
		{name: "a first message on its way", world: world{record: ready(), sending: true}, state: background.StateWorking},
		{name: "a chat not yet started", world: world{record: record.Record{State: record.StatePending, Prompt: "go"}}, state: background.StateWorking},
		{name: "a screen that has not come to rest", world: world{record: ready(), steps: done(), owed: true}, state: background.StateWorking},
		{name: "an agent asking for a permission", world: world{record: ready(), steps: after(asking)}, state: background.StateWaiting, asks: "Bash"},
		{
			name:  "a question in the terminal, such as trusting a folder",
			world: world{record: ready(), steps: []step{running(), sent()}, asked: terminal.Wait{Waiting: true, Kind: "workspace_trust"}},
			state: background.StateWaiting, asks: "workspace_trust",
		},
		{name: "nothing", world: world{record: ready(), steps: done()}, state: background.StateQuiet},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := judge(t, tc.world).Of(t.Context(), threadID)

			require.NoError(t, err)
			assert.Equal(t, tc.state, got.State)
			assert.Equal(t, tc.asks, got.Asks)
		})
	}
}

func TestJudgeOf_SaysWhenALimitEnds(t *testing.T) {
	soon := time.Date(2030, 1, 2, 15, 0, 0, 0, time.UTC)
	week := soon.AddDate(0, 0, 3)
	half, full := 50.0, 100.0
	tests := []struct {
		name   string
		limits []modeltelemetry.RateLimitWindow
		want   time.Time
	}{
		{name: "the provider says nothing"},
		{
			name: "the window that is full ends it",
			limits: []modeltelemetry.RateLimitWindow{
				{ID: "5h", UsedPercent: &full, ResetsAt: &soon},
				{ID: "7d", UsedPercent: &half, ResetsAt: &week},
			},
			want: soon,
		},
		{name: "a window with no end", limits: []modeltelemetry.RateLimitWindow{{ID: "5h", UsedPercent: &full}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			limited := world{record: ready(), steps: after(failed(turn.Failed{Reason: turn.ReasonTurnFailed, Kind: "limit"})), limits: tc.limits}

			got, err := judge(t, limited).Of(t.Context(), threadID)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got.ResetsAt)
		})
	}
}

func TestJudgeOf_ReportsWhatItCouldNotRead(t *testing.T) {
	boom := errors.New("boom")
	broken := reading{err: boom}

	_, err := quiet.New(quiet.Deps{Ledger: broken, Records: broken}).Of(t.Context(), threadID)

	require.ErrorIs(t, err, boom)
}
