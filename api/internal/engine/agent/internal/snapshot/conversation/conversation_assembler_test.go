package conversation_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/conversationfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
)

var (
	_ delivery.Handoffs           = conversation.Briefing(nil)
	_ handoff.Conversations       = conversation.Briefing(nil)
	_ swapdep.SwitchConversations = conversation.Windowing(nil)
)

func whole(
	ctx context.Context,
	a conversationfix.Assembled,
	_ time.Time,
) (
	string,
	error,
) {
	return a.Whole(ctx, conversationfix.AssembleChat)
}

func since(
	ctx context.Context,
	a conversationfix.Assembled,
	leftAt time.Time,
) (
	string,
	error,
) {
	return a.Since(ctx, conversationfix.AssembleChat, leftAt)
}

func TestConversationAssemblerAssembles(t *testing.T) {
	turns := []ledger.Turn{
		conversationfix.TurnAt(1, turn.RoleUser, "hi"),
		{Role: chat.TurnRoleAssistant, Provider: "claude", Text: "hello", At: time.Unix(2, 0).UTC()},
		{Role: chat.TurnRoleHarness, Provider: "codex", Text: "tick", At: time.Unix(3, 0).UTC()},
	}
	everything := "user: hi\n\nassistant (claude): hello\n\ncodex harness (injected, NOT the user): tick\n\n"
	tick := "codex harness (injected, NOT the user): tick\n\n"
	long := append([]ledger.Turn{conversationfix.TurnAt(0, turn.RoleUser, "ask")}, conversationfix.Numbered(25)...)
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
		via        conversationfix.AssembleFunc
		leftAt     time.Time
		want       string
	}{
		{name: "fresh renders every turn in the fresh wrapper", TurnSource: turns, via: conversationfix.Fresh, want: "FRESH[" + everything + "]"},
		{name: "whole equals fresh", TurnSource: turns, via: whole, want: "FRESH[" + everything + "]"},
		{
			name: "resumed keeps only turns after the departure in the resume wrapper", TurnSource: turns, via: conversationfix.Resumed,
			leftAt: time.Unix(1, 0).UTC(), want: "RESUME[assistant (claude): hello\n\n" + tick + "]",
		},
		{name: "since equals resumed", TurnSource: turns, via: since, leftAt: time.Unix(2, 0).UTC(), want: "RESUME[" + tick + "]"},
		{name: "a clear hides the turns before it", TurnSource: turns, cleared: time.Unix(2, 0).UTC(), via: conversationfix.Fresh, want: "FRESH[" + tick + "]"},
		{
			name: "a departure later than the clear wins", TurnSource: turns, cleared: time.Unix(1, 0).UTC(), via: since,
			leftAt: time.Unix(2, 0).UTC(), want: "RESUME[" + tick + "]",
		},
		{
			name: "resumed with a zero departure never pins the first ask", TurnSource: long, via: conversationfix.Resumed,
			want: "RESUME[" + note + recent + "]",
		},
		{name: "nothing to say renders nothing", via: conversationfix.Fresh},
		{name: "nothing after the departure renders nothing", TurnSource: turns, via: conversationfix.Resumed, leftAt: time.Unix(9, 0).UTC()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := conversationfix.Assembler(conversationfix.KnownThread(), conversationfix.FakeTurns{TurnSource: c.TurnSource}, conversationfix.FakeStates{ClearedAt: c.cleared})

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
		threads    *feedfix.FakeThreads
		TurnSource conversationfix.FakeTurns
		states     conversationfix.FakeStates
		target     error
	}{
		{name: "unknown thread", threads: &feedfix.FakeThreads{}, target: frame.ErrThreadNotFound},
		{name: "presence failure", threads: &feedfix.FakeThreads{Err: boom}, target: boom},
		{name: "turns failure", threads: conversationfix.KnownThread(), TurnSource: conversationfix.FakeTurns{Err: boom}, target: boom},
		{name: "state failure", threads: conversationfix.KnownThread(), states: conversationfix.FakeStates{Err: boom}, target: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := conversationfix.Assembler(c.threads, c.TurnSource, c.states)

			_, err := a.AssembleFresh(t.Context(), conversationfix.AssembleChat)

			require.ErrorIs(t, err, c.target)
		})
	}
}

func TestConversationAssemblerTurnsPassesTheReaderThrough(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name       string
		TurnSource conversationfix.FakeTurns
		Err        error
	}{
		{name: "turns", TurnSource: conversationfix.FakeTurns{TurnSource: conversationfix.Numbered(2)}},
		{name: "failure", TurnSource: conversationfix.FakeTurns{Err: boom}, Err: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := conversationfix.Assembler(conversationfix.KnownThread(), c.TurnSource, conversationfix.FakeStates{})

			got, err := a.Turns(t.Context(), conversationfix.AssembleChat)

			require.ErrorIs(t, err, c.Err)
			assert.Equal(t, c.TurnSource.TurnSource, got)
		})
	}
}
