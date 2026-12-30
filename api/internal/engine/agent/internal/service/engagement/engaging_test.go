package engagement_test

import (
	"context"
	"errors"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/engagement"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/mover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/seal"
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
	verdict  background.State
	judgeErr error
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

func (f ledgerFake) Append(
	context.Context,
	string,
	...ledgerrow.Row,
) (
	[]ledgerrow.Row,
	ledger.State,
	error,
) {
	return nil, ledger.State{}, nil
}

func (f ledgerFake) Do(
	_ context.Context,
	chatID string,
	decide func(ledger.State) ([]ledgerrow.Row, error),
) (
	[]ledgerrow.Row,
	ledger.State,
	error,
) {
	held := ledger.Fold(chatID, f.rows)
	if f.rowsErr != nil {
		return nil, held, f.rowsErr
	}
	_, err := decide(held)
	return nil, held, err
}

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
	return engagement.New(f, f, ledgerFake{f}, seal.NewBook(), &recordFake{}, judgeFake{state: f.verdict, err: f.judgeErr})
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
	tests := []struct {
		name string
		chat chatFake
		want bool
	}{
		{"a quiet chat", chatFake{state: "ready", verdict: background.StateQuiet}, false},
		{"one being set up", chatFake{state: "pending", verdict: background.StateQuiet}, true},
		{"one with a turn running", chatFake{state: "running", verdict: background.StateQuiet}, true},
		{"one the judge finds working", chatFake{state: "ready", verdict: background.StateWorking}, true},
		{"one that waits for a person", chatFake{state: "ready", verdict: background.StateWaiting}, true},
		{"one that failed and is quiet", chatFake{state: "failed", verdict: background.StateQuiet}, false},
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

type judgeFake struct {
	state background.State
	err   error
}

func (f judgeFake) Of(
	context.Context,
	string,
) (
	quiet.Verdict,
	error,
) {
	return quiet.Verdict{State: f.state}, f.err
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
		{"the ledger", chatFake{state: "ready", rowsErr: errBoom, judgeErr: errBoom}},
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

func TestSeal(t *testing.T) {
	tests := []struct {
		name    string
		chat    chatFake
		written bool
		sealed  bool
	}{
		{"a chat nobody wrote in is sealed", chatFake{}, false, true},
		{"one with a person's message on its way is not", chatFake{rows: []ledgerrow.Row{queued(t, "")}}, true, false},
		{"one with a person's turn is not", chatFake{turns: said(chat.TurnRoleUser, background.AuthorPerson)}, true, false},
		{"one only an extension wrote in is", chatFake{rows: []ledgerrow.Row{queued(t, background.AuthorExtension)}}, false, true},
		{"one that is gone is not", chatFake{stateErr: errGone}, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			seals := seal.NewBook()

			written, err := engagement.New(tc.chat, tc.chat, ledgerFake{tc.chat}, seals, &recordFake{}, judgeFake{}).Seal(t.Context(), "c")

			require.NoError(t, err)
			assert.Equal(t, tc.written, written)
			assert.Equal(t, tc.sealed, seals.Sealed("c"))
		})
	}
}

func TestSeal_AFailureLeavesTheChatOpen(t *testing.T) {
	tests := []struct {
		name string
		chat chatFake
	}{
		{"the record", chatFake{stateErr: errBoom}},
		{"the ledger", chatFake{rowsErr: errBoom}},
		{"the turns", chatFake{turnsErr: errBoom}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			seals := seal.NewBook()

			_, err := engagement.New(tc.chat, tc.chat, ledgerFake{tc.chat}, seals, &recordFake{}, judgeFake{}).Seal(t.Context(), "c")

			require.ErrorIs(t, err, errBoom)
			assert.False(t, seals.Sealed("c"))
		})
	}
}

func TestUnseal(t *testing.T) {
	seals := seal.NewBook()
	service := engagement.New(chatFake{}, chatFake{}, ledgerFake{}, seals, &recordFake{}, judgeFake{})
	_, err := service.Seal(t.Context(), "c")
	require.NoError(t, err)

	service.Unseal("c")

	assert.False(t, seals.Sealed("c"))
}

type recordFake struct {
	held     record.Record
	getErr   error
	applyErr error
	applied  []asynxModels.Command[record.Record]
}

func (f *recordFake) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return f.held, f.getErr
}

func (f *recordFake) Apply(
	_ context.Context,
	command asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	f.applied = append(f.applied, command)
	return f.held, f.applyErr
}

func TestKeep(t *testing.T) {
	written := []asynxModels.Command[record.Record]{mover.Relocate{ThreadID: "c", Cwd: "/row"}}
	tests := []struct {
		name    string
		records recordFake
		applied []asynxModels.Command[record.Record]
		err     error
	}{
		{"a record without a directory takes the row's", recordFake{}, written, nil},
		{"one with a directory keeps its own", recordFake{held: record.Record{Cwd: "/own"}}, nil, nil},
		{"a chat that is gone needs none", recordFake{getErr: errGone}, nil, nil},
		{"an unreadable record", recordFake{getErr: errBoom}, nil, errBoom},
		{"a record that cannot be written", recordFake{applyErr: errBoom}, written, errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := tc.records
			service := engagement.New(chatFake{}, chatFake{}, ledgerFake{}, seal.NewBook(), &records, judgeFake{})

			err := service.Keep(t.Context(), "c", "/row")

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.applied, records.applied)
		})
	}
}
