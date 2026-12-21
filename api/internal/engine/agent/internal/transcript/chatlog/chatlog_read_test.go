package chatlog_test

import (
	"errors"
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog/fold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/foldfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
)

var errChatLog = errors.New("boom")

type chatLogCase struct {
	name    string
	Threads ingestfix.FakeThreads
	Ledger  error
	wantErr error
}

func (tc chatLogCase) read(
	t *testing.T,
) (
	[]chatlog.Turn,
	error,
) {
	t.Helper()
	b := &foldfix.RowBook{T: t, Err: tc.Ledger}
	b.Open("T1", "hi")
	b.Say("", "m1", "hello")
	b.Add(modelledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1"})
	return chatlog.NewRead(tc.Threads, fold.NewReadTurns(b)).ReadChatLog(t.Context(), foldfix.ReadChat)
}

func TestChatlogReadChatLogSaysWhoSpokeInOrder(t *testing.T) {
	tc := chatLogCase{Threads: ingestfix.FakeThreads{StubbedPresent: map[string]bool{foldfix.ReadChat: true}}}

	got, err := tc.read(t)

	require.NoError(t, err)
	assert.Equal(t, []chatlog.Turn{{Speaker: "user", Body: "hi"}, {Speaker: "assistant (p1)", Body: "hello"}}, got)
}

func TestChatlogReadChatLogFailures(t *testing.T) {
	present := ingestfix.FakeThreads{StubbedPresent: map[string]bool{foldfix.ReadChat: true}}
	cases := []chatLogCase{
		{name: "a thread that is gone", Threads: ingestfix.FakeThreads{StubbedPresent: map[string]bool{}}, wantErr: chatlog.ErrChatLogThreadAbsent},
		{name: "a presence failure", Threads: ingestfix.FakeThreads{Err: errChatLog}, wantErr: errChatLog},
		{name: "a ledger failure", Threads: present, Ledger: errChatLog, wantErr: errChatLog},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.read(t)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Nil(t, got)
		})
	}
}
