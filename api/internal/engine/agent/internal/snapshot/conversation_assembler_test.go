package snapshot_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const (
	freshWrapper  = "FRESH[{conversation}]"
	resumeWrapper = "RESUME[{conversation}]"
	assembleChat  = "t1"
)

var (
	_ store.Handoffs                = (*snapshot.ConversationAssembler)(nil)
	_ snapshot.Conversations        = (*snapshot.ConversationAssembler)(nil)
	_ lifecycle.SwitchConversations = (*snapshot.ConversationAssembler)(nil)
)

type fakeTurns struct {
	turns []modelledger.Turn
	err   error
}

func (f fakeTurns) Turns(
	context.Context,
	string,
) (
	[]modelledger.Turn,
	error,
) {
	return f.turns, f.err
}

type fakeStates struct {
	clearedAt time.Time
	err       error
}

func (f fakeStates) State(
	_ context.Context,
	threadID string,
) (
	st transcript.AliasLedgerState,
	err error,
) {
	if f.err != nil {
		return st, f.err
	}
	st = transcript.AliasLedgerState{ChatID: threadID}
	if f.clearedAt.IsZero() {
		return st, nil
	}
	row, err := ledger.NewRow(ledger.KindSessionBound, "", "", ledger.SessionBound{
		Provider: "p1", SessionID: "s1", Cause: ledger.CauseCleared,
	})
	if err != nil {
		return st, err
	}
	row.At = f.clearedAt
	st.Apply(row)
	return st, nil
}

func turnAt(
	second int,
	role string,
	text string,
) modelledger.Turn {
	return modelledger.Turn{Role: role, Text: text, At: time.Unix(int64(second), 0).UTC()}
}

func numbered(
	n int,
) (
	turns []modelledger.Turn,
) {
	for i := 1; i <= n; i++ {
		turns = append(turns, turnAt(i, domain.TurnRoleAssistant, "turn-"+strconv.Itoa(i)))
	}
	return turns
}

func assembler(
	threads *fakeThreads,
	turns fakeTurns,
	states fakeStates,
) *snapshot.ConversationAssembler {
	return snapshot.NewConversationAssembler(threads, turns, states, freshWrapper, resumeWrapper)
}

func knownThread() *fakeThreads {
	return &fakeThreads{present: map[string]bool{assembleChat: true}}
}

type assembleFunc func(
	context.Context,
	*snapshot.ConversationAssembler,
	time.Time,
) (
	string,
	error,
)

func fresh(
	ctx context.Context,
	a *snapshot.ConversationAssembler,
	_ time.Time,
) (
	string,
	error,
) {
	return a.AssembleFresh(ctx, assembleChat)
}

func whole(
	ctx context.Context,
	a *snapshot.ConversationAssembler,
	_ time.Time,
) (
	string,
	error,
) {
	return a.Whole(ctx, assembleChat)
}

func resumed(
	ctx context.Context,
	a *snapshot.ConversationAssembler,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.AssembleResumed(ctx, assembleChat, leftAt)
}

func since(
	ctx context.Context,
	a *snapshot.ConversationAssembler,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.Since(ctx, assembleChat, leftAt)
}

func TestConversationAssemblerAssembles(t *testing.T) {
	turns := []modelledger.Turn{
		turnAt(1, turn.RoleUser, "hi"),
		{Role: domain.TurnRoleAssistant, Provider: "claude", Text: "hello", At: time.Unix(2, 0).UTC()},
		{Role: domain.TurnRoleHarness, Provider: "codex", Text: "tick", At: time.Unix(3, 0).UTC()},
	}
	everything := "user: hi\n\nassistant (claude): hello\n\ncodex harness (injected, NOT the user): tick\n\n"
	tick := "codex harness (injected, NOT the user): tick\n\n"
	long := append([]modelledger.Turn{turnAt(0, turn.RoleUser, "ask")}, numbered(25)...)
	var recent string
	for i := 6; i <= 25; i++ {
		recent += "assistant: turn-" + strconv.Itoa(i) + "\n\n"
	}
	note := "[6 earlier turns are omitted here; below are the most recent 20 of 26. " +
		"Call get_chat_log with chatId=\"t1\" to read them.]\n\n"
	cases := []struct {
		name    string
		turns   []modelledger.Turn
		cleared time.Time
		via     assembleFunc
		leftAt  time.Time
		want    string
	}{
		{name: "fresh renders every turn in the fresh wrapper", turns: turns, via: fresh, want: "FRESH[" + everything + "]"},
		{name: "whole equals fresh", turns: turns, via: whole, want: "FRESH[" + everything + "]"},
		{
			name: "resumed keeps only turns after the departure in the resume wrapper", turns: turns, via: resumed,
			leftAt: time.Unix(1, 0).UTC(), want: "RESUME[assistant (claude): hello\n\n" + tick + "]",
		},
		{name: "since equals resumed", turns: turns, via: since, leftAt: time.Unix(2, 0).UTC(), want: "RESUME[" + tick + "]"},
		{name: "a clear hides the turns before it", turns: turns, cleared: time.Unix(2, 0).UTC(), via: fresh, want: "FRESH[" + tick + "]"},
		{
			name: "a departure later than the clear wins", turns: turns, cleared: time.Unix(1, 0).UTC(), via: since,
			leftAt: time.Unix(2, 0).UTC(), want: "RESUME[" + tick + "]",
		},
		{
			name: "resumed with a zero departure never pins the first ask", turns: long, via: resumed,
			want: "RESUME[" + note + recent + "]",
		},
		{name: "nothing to say renders nothing", via: fresh},
		{name: "nothing after the departure renders nothing", turns: turns, via: resumed, leftAt: time.Unix(9, 0).UTC()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := assembler(knownThread(), fakeTurns{turns: c.turns}, fakeStates{clearedAt: c.cleared})

			got, err := c.via(t.Context(), a, c.leftAt)

			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestConversationAssemblerFailures(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name    string
		threads *fakeThreads
		turns   fakeTurns
		states  fakeStates
		target  error
	}{
		{name: "unknown thread", threads: &fakeThreads{}, target: snapshot.ErrThreadNotFound},
		{name: "presence failure", threads: &fakeThreads{err: boom}, target: boom},
		{name: "turns failure", threads: knownThread(), turns: fakeTurns{err: boom}, target: boom},
		{name: "state failure", threads: knownThread(), states: fakeStates{err: boom}, target: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := assembler(c.threads, c.turns, c.states)

			_, err := a.AssembleFresh(t.Context(), assembleChat)

			require.ErrorIs(t, err, c.target)
		})
	}
}

func TestConversationAssemblerTurnsPassesTheReaderThrough(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name  string
		turns fakeTurns
		err   error
	}{
		{name: "turns", turns: fakeTurns{turns: numbered(2)}},
		{name: "failure", turns: fakeTurns{err: boom}, err: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := assembler(knownThread(), c.turns, fakeStates{})

			got, err := a.Turns(t.Context(), assembleChat)

			require.ErrorIs(t, err, c.err)
			assert.Equal(t, c.turns.turns, got)
		})
	}
}
