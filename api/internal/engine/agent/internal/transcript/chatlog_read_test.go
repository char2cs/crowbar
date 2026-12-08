package transcript_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

var errChatLog = errors.New("boom")

type chatLogCase struct {
	name    string
	threads fakeThreads
	ledger  error
	wantErr error
}

func (tc chatLogCase) read(
	t *testing.T,
) (
	[]transcript.ChatlogTurn,
	error,
) {
	t.Helper()
	b := &rowBook{t: t, err: tc.ledger}
	b.open("T1", "hi")
	b.say("", "m1", "hello")
	b.add(ledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1"})
	return transcript.NewChatlogRead(tc.threads, transcript.NewReadTurns(b)).ReadChatLog(t.Context(), readChat)
}

func TestChatlogReadChatLogSaysWhoSpokeInOrder(t *testing.T) {
	tc := chatLogCase{threads: fakeThreads{present: map[string]bool{readChat: true}}}

	got, err := tc.read(t)

	require.NoError(t, err)
	assert.Equal(t, []transcript.ChatlogTurn{{Speaker: "user", Body: "hi"}, {Speaker: "assistant (p1)", Body: "hello"}}, got)
}

func TestChatlogReadChatLogFailures(t *testing.T) {
	present := fakeThreads{present: map[string]bool{readChat: true}}
	cases := []chatLogCase{
		{name: "a thread that is gone", threads: fakeThreads{present: map[string]bool{}}, wantErr: transcript.ErrChatLogThreadAbsent},
		{name: "a presence failure", threads: fakeThreads{err: errChatLog}, wantErr: errChatLog},
		{name: "a ledger failure", threads: present, ledger: errChatLog, wantErr: errChatLog},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.read(t)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Nil(t, got)
		})
	}
}
