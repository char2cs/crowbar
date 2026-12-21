package conversation_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
)

var (
	_ delivery.Handoffs           = conversation.Briefing(nil)
	_ handoff.Conversations       = conversation.Briefing(nil)
	_ swapdep.SwitchConversations = conversation.Windowing(nil)
)

func whole(
	ctx context.Context,
	a Assembled,
	_ time.Time,
) (
	string,
	error,
) {
	return a.Whole(ctx, AssembleChat)
}

func since(
	ctx context.Context,
	a Assembled,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.Since(ctx, AssembleChat, leftAt)
}

func TestConversationAssemblerAssembles(t *testing.T) {
	turns := []ledger.Turn{
		TurnAt(1, turn.RoleUser, "hi"),
		{Role: chat.TurnRoleAssistant, Provider: "claude", Text: "hello", At: time.Unix(2, 0).UTC()},
		{Role: chat.TurnRoleHarness, Provider: "codex", Text: "tick", At: time.Unix(3, 0).UTC()},
	}
	everything := "user: hi\n\nassistant (claude): hello\n\ncodex harness (injected, NOT the user): tick\n\n"
	tick := "codex harness (injected, NOT the user): tick\n\n"
	long := append([]ledger.Turn{TurnAt(0, turn.RoleUser, "ask")}, Numbered(25)...)
	var recent string
	for i := 6; i <= 25; i++ {
		recent += "assistant: turn-" + strconv.Itoa(i) + "\n\n"
	}
	note := "[6 earlier turns are omitted here; below are the most recent 20 of 26. " +
		"Call get_chat_log with chatId=\"t1\" to read them.]\n\n"
	cases := []struct {
		name       string
		TurnSource []ledger.Turn
		cleared    time.Time
		via        AssembleFunc
		leftAt     time.Time
		want       string
	}{
		{name: "fresh renders every turn in the fresh wrapper", TurnSource: turns, via: Fresh, want: "FRESH[" + everything + "]"},
		{name: "whole equals fresh", TurnSource: turns, via: whole, want: "FRESH[" + everything + "]"},
		{
			name: "resumed keeps only turns after the departure in the resume wrapper", TurnSource: turns, via: Resumed,
			leftAt: time.Unix(1, 0).UTC(), want: "RESUME[assistant (claude): hello\n\n" + tick + "]",
		},
		{name: "since equals resumed", TurnSource: turns, via: since, leftAt: time.Unix(2, 0).UTC(), want: "RESUME[" + tick + "]"},
		{name: "a clear hides the turns before it", TurnSource: turns, cleared: time.Unix(2, 0).UTC(), via: Fresh, want: "FRESH[" + tick + "]"},
		{
			name: "a departure later than the clear wins", TurnSource: turns, cleared: time.Unix(1, 0).UTC(), via: since,
			leftAt: time.Unix(2, 0).UTC(), want: "RESUME[" + tick + "]",
		},
		{
			name: "resumed with a zero departure never pins the first ask", TurnSource: long, via: Resumed,
			want: "RESUME[" + note + recent + "]",
		},
		{name: "nothing to say renders nothing", via: Fresh},
		{name: "nothing after the departure renders nothing", TurnSource: turns, via: Resumed, leftAt: time.Unix(9, 0).UTC()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := Assembler(KnownThread(), FakeTurns{TurnSource: c.TurnSource}, FakeStates{ClearedAt: c.cleared})

			got, err := c.via(t.Context(), a, c.leftAt)

			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestConversationAssemblerFailures(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name       string
		threads    *FakeThreads
		TurnSource FakeTurns
		states     FakeStates
		target     error
	}{
		{name: "unknown thread", threads: &FakeThreads{}, target: frame.ErrThreadNotFound},
		{name: "presence failure", threads: &FakeThreads{Err: boom}, target: boom},
		{name: "turns failure", threads: KnownThread(), TurnSource: FakeTurns{Err: boom}, target: boom},
		{name: "state failure", threads: KnownThread(), states: FakeStates{Err: boom}, target: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := Assembler(c.threads, c.TurnSource, c.states)

			_, err := a.AssembleFresh(t.Context(), AssembleChat)

			require.ErrorIs(t, err, c.target)
		})
	}
}

func TestConversationAssemblerTurnsPassesTheReaderThrough(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name       string
		TurnSource FakeTurns
		Err        error
	}{
		{name: "turns", TurnSource: FakeTurns{TurnSource: Numbered(2)}},
		{name: "failure", TurnSource: FakeTurns{Err: boom}, Err: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := Assembler(KnownThread(), c.TurnSource, FakeStates{})

			got, err := a.Turns(t.Context(), AssembleChat)

			require.ErrorIs(t, err, c.Err)
			assert.Equal(t, c.TurnSource.TurnSource, got)
		})
	}
}

const (
	freshWrapper  = "FRESH[{conversation}]"
	resumeWrapper = "RESUME[{conversation}]"
	AssembleChat  = "t1"
)

type FakeTurns struct {
	TurnSource []modelledger.Turn
	Err        error
}

func (f FakeTurns) Turns(
	context.Context,
	string,
) (
	[]modelledger.Turn,
	error,
) {
	return f.TurnSource, f.Err
}

type FakeStates struct {
	ClearedAt time.Time
	Err       error
}

func (f FakeStates) State(
	_ context.Context,
	threadID string,
) (
	st modelledger.State,
	err error,
) {
	if f.Err != nil {
		return st, f.Err
	}
	st = modelledger.State{ChatID: threadID}
	if f.ClearedAt.IsZero() {
		return st, nil
	}
	row, err := modelledger.NewRow(modelledger.KindSessionBound, "", "", session.Bound{
		Provider: "p1", SessionID: "s1", Cause: runner.CauseCleared,
	})
	if err != nil {
		return st, err
	}
	row.At = f.ClearedAt
	st.Apply(row)
	return st, nil
}

func TurnAt(
	second int,
	role string,
	text string,
) modelledger.Turn {
	return modelledger.Turn{Role: role, Text: text, At: time.Unix(int64(second), 0).UTC()}
}

func Numbered(
	n int,
) (
	turns []modelledger.Turn,
) {
	for i := 1; i <= n; i++ {
		turns = append(turns, TurnAt(i, chat.TurnRoleAssistant, "turn-"+strconv.Itoa(i)))
	}
	return turns
}

func Assembler(
	threads *FakeThreads,
	turns FakeTurns,
	states FakeStates,
) Assembled {
	briefing, windowing := conversation.NewAssembler(threads, turns, states, freshWrapper, resumeWrapper)
	return Assembled{Briefing: briefing, windowing: windowing}
}

type Assembled struct {
	conversation.Briefing
	windowing conversation.Windowing
}

func (a Assembled) Whole(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return a.windowing.Whole(ctx, threadID)
}

func (a Assembled) Since(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.windowing.Since(ctx, threadID, leftAt)
}

func KnownThread() *FakeThreads {
	return &FakeThreads{StubbedPresent: map[string]bool{AssembleChat: true}}
}

type AssembleFunc func(
	context.Context,
	Assembled,
	time.Time,
) (
	string,
	error,
)

func Fresh(
	ctx context.Context,
	a Assembled,
	_ time.Time,
) (
	string,
	error,
) {
	return a.AssembleFresh(ctx, AssembleChat)
}

func Resumed(
	ctx context.Context,
	a Assembled,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.AssembleResumed(ctx, AssembleChat, leftAt)
}

type FakeThreads struct {
	StubbedPresent map[string]bool
	Err            error
	Absent         int
	calls          int
	mu             sync.Mutex
}

func (f *FakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.Err != nil {
		return false, f.Err
	}
	if f.Absent > 0 && f.calls > f.Absent {
		return false, nil
	}
	return f.StubbedPresent[threadID], nil
}
