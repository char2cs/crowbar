package typed_test

import (
	"testing"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (f *typing) append(
	t *testing.T,
	kind ledger.Kind,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, "T-1", "", body)
	require.NoError(t, err)
	_, _, err = f.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestMessage_WhatOnlyAWorkingCLITakes(t *testing.T) {
	needsRestart := func(f *typing) { f.restart = true }
	cases := []struct {
		name  string
		text  string
		setup func(*typing)
		want  string
	}{
		{"a changed model", "hello", needsRestart, "\x1b[200~hello\x1b[201~\r"},
		{"a command", "/context", func(*typing) {}, "\x1b[200~/context\n\x1b[201~\r"},
		{"a shell sigil", "!ls", func(*typing) {}, "\x1b[200~ !ls\x1b[201~\r"},
		{"a tab", "a\tb", func(*typing) {}, "\x1b[200~a\tb\x1b[201~\r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newTyping(t)
			tc.setup(f)
			_, idle, err := f.send(t, tc.text)
			require.NoError(t, err)
			f.append(t, ledger.KindTurnStarted, session.TurnStarted{RunnerID: runnerID, Provider: "claude"})

			_, working, err := f.send(t, tc.text)

			require.NoError(t, err)
			assert.False(t, idle)
			assert.True(t, working)
			assert.Equal(t, []string{tc.want}, f.term.writes)
		})
	}
}

func TestMessage_AWorkingCLIIsNotGiven(t *testing.T) {
	moved := func(
		t *testing.T,
		f *typing,
	) {
		t.Helper()
		f.append(t, ledger.KindMove, runner.Move{Phase: runner.MoveRequested, RequestID: "m-1", ToDir: "/new"})
		f.append(t, ledger.KindMove, runner.Move{Phase: ledgermove.Done, RequestID: "m-1", FromDir: "/old", ToDir: "/new", Note: "moved to /new\n"})
	}
	asked := func(
		t *testing.T,
		f *typing,
	) {
		t.Helper()
		f.append(t, ledger.KindAsk, session.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true})
	}
	cases := []struct {
		name  string
		text  string
		setup func(*testing.T, *typing)
	}{
		{"anything while its question is open", "hello", asked},
		{"a command behind the note of a move", "/context", moved},
		{"a command behind the note of a thread", "/context", func(
			_ *testing.T,
			f *typing,
		) {
			f.lead = "a thread is meant\n"
		}},
		{"a command on several lines", "/review one\ntwo", func(
			*testing.T,
			*typing,
		) {
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newTyping(t)
			f.append(t, ledger.KindTurnStarted, session.TurnStarted{RunnerID: runnerID, Provider: "claude"})
			tc.setup(t, f)

			_, handled, err := f.send(t, tc.text)

			require.NoError(t, err)
			assert.False(t, handled)
			assert.Empty(t, f.term.writes)
		})
	}
}
