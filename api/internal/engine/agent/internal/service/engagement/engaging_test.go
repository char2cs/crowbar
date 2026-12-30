package engagement_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/engagement"
)

var (
	errBoom = errors.New("boom")
	errGone = problem.New(problem.NotFound, "thread: not found")
)

type chatFake struct {
	state    string
	stateErr error
	turns    []chat.LedgerTurn
	turnsErr error
	rows     []ledgerrow.Row
	rowsErr  error
}

func (f chatFake) State(
	context.Context,
	string,
) (
	string,
	error,
) {
	return f.state, f.stateErr
}

func (f chatFake) Turns(
	context.Context,
	string,
) (
	[]chat.LedgerTurn,
	error,
) {
	return f.turns, f.turnsErr
}

type ledgerFake struct{ chatFake }

func (f ledgerFake) State(
	_ context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	return ledger.Fold(chatID, f.rows), f.rowsErr
}

func of(
	f chatFake,
) engagement.Engagement {
	return engagement.New(f, f, ledgerFake{f})
}

func row[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID string,
	body B,
) ledgerrow.Row {
	t.Helper()
	made, err := ledgerrow.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return made
}

func queued(
	t *testing.T,
	sender background.Author,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindUserMessage, "T1", prompt.UserMessage{
		RequestID: "r1", Text: "hi", Origin: prompt.OriginCrowbar, Sender: sender,
	})
}

func said(
	role string,
	author background.Author,
) []chat.LedgerTurn {
	return []chat.LedgerTurn{{Role: role, Author: author}}
}

func TestWorking(t *testing.T) {
	running := row(t, ledgerrow.KindTurnStarted, "T1", turn.Turn{ID: "T1"})
	tests := []struct {
		name string
		chat chatFake
		want bool
	}{
		{"an idle chat", chatFake{state: "ready"}, false},
		{"one being set up", chatFake{state: "pending"}, true},
		{"one with a turn running", chatFake{state: "running"}, true},
		{"a turn the record does not show yet", chatFake{state: "ready", rows: []ledgerrow.Row{running}}, true},
		{"a message on its way", chatFake{state: "ready", rows: []ledgerrow.Row{queued(t, background.AuthorExtension)}}, true},
		{"one that failed", chatFake{state: "failed"}, false},
		{"one that is gone", chatFake{stateErr: errGone}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := of(tc.chat).Working(t.Context(), "c")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPersonWrote(t *testing.T) {
	tests := []struct {
		name string
		chat chatFake
		want bool
	}{
		{"nobody said anything", chatFake{}, false},
		{"a person's turn", chatFake{turns: said(chat.TurnRoleUser, background.AuthorPerson)}, true},
		{"an extension's turn", chatFake{turns: said(chat.TurnRoleUser, background.AuthorExtension)}, false},
		{"an agent's turn", chatFake{turns: said(chat.TurnRoleUser, background.AuthorAgent)}, false},
		{"a note of Crowbar's own", chatFake{turns: said(chat.TurnRoleUser, "")}, false},
		{"what the harness injected", chatFake{turns: said(chat.TurnRoleHarness, "")}, false},
		{"a person's message that has not started", chatFake{rows: []ledgerrow.Row{queued(t, "")}}, true},
		{"an extension's message that has not started", chatFake{rows: []ledgerrow.Row{queued(t, background.AuthorExtension)}}, false},
		{"a chat that is gone", chatFake{stateErr: errGone}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := of(tc.chat).PersonWrote(t.Context(), "c")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestEngagement_FailuresSurface(t *testing.T) {
	tests := []struct {
		name string
		chat chatFake
	}{
		{"the record", chatFake{stateErr: errBoom}},
		{"the ledger", chatFake{state: "ready", rowsErr: errBoom}},
		{"the turns", chatFake{state: "ready", turnsErr: errBoom}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, wrote := of(tc.chat).PersonWrote(t.Context(), "c")
			_, working := of(tc.chat).Working(t.Context(), "c")

			assert.ErrorIs(t, errors.Join(wrote, working), errBoom)
		})
	}
}
