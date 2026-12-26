package chatlog_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainchat "github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

var errChatLog = errors.New("boom")

type chatLogCase struct {
	name    string
	Threads FakeThreads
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
	b := &RowBook{T: t, Err: tc.Ledger}
	b.Open("T1", "hi")
	b.Say("", "m1", "hello")
	b.Add(modelledger.KindTurnEnded, "T1", "", ledgerturn.Ended{Status: "done", RunnerID: "run-1"})
	return chatlog.NewRead(tc.Threads, chatlog.NewReadTurns(b)).ReadChatLog(t.Context(), ReadChat)
}

func TestChatlogReadChatLogSaysWhoSpokeInOrder(t *testing.T) {
	tc := chatLogCase{Threads: FakeThreads{StubbedPresent: map[string]bool{ReadChat: true}}}

	got, err := tc.read(t)

	require.NoError(t, err)
	assert.Equal(t, []chatlog.Turn{{Speaker: "user", Body: "hi"}, {Speaker: "assistant (p1)", Body: "hello"}}, got)
}

func TestChatlogReadChatLogFailures(t *testing.T) {
	present := FakeThreads{StubbedPresent: map[string]bool{ReadChat: true}}
	cases := []chatLogCase{
		{name: "a thread that is gone", Threads: FakeThreads{StubbedPresent: map[string]bool{}}, wantErr: chatlog.ErrChatLogThreadAbsent},
		{name: "a presence failure", Threads: FakeThreads{Err: errChatLog}, wantErr: errChatLog},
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

const ReadChat = "chat-1"

type RowBook struct {
	T    *testing.T
	Rows []modelledger.Row
	Err  error
}

func (b *RowBook) Read(
	_ context.Context,
	_ string,
	afterSeq int64,
	limit int,
) (
	page []modelledger.Row,
	err error,
) {
	if b.Err != nil {
		return nil, b.Err
	}
	for _, r := range b.Rows {
		if r.Seq > afterSeq && len(page) < limit {
			page = append(page, r)
		}
	}
	return page, nil
}

func (b *RowBook) View(
	context.Context,
	string,
	func(modelledger.State) error,
) error {
	return nil
}

func (b *RowBook) Watch(
	context.Context,
	string,
) (
	modelledger.State,
	<-chan struct{},
	error,
) {
	return modelledger.State{}, nil, nil
}

func (b *RowBook) Add(
	kind modelledger.Kind,
	turnID string,
	scope string,
	body any,
) {
	b.T.Helper()
	r, err := modelledger.NewRow(kind, turnID, scope, body)
	require.NoError(b.T, err)
	r.ChatID, r.Seq = ReadChat, int64(len(b.Rows)+1)
	r.At = time.Unix(1_700_000_000+r.Seq, 0).UTC()
	b.Rows = append(b.Rows, r)
}

func (b *RowBook) Open(
	turnID string,
	text string,
) {
	b.Add(modelledger.KindUserMessage, turnID, "", prompt.UserMessage{Text: text, Origin: ledgerprompt.OriginProvider})
	b.Add(modelledger.KindTurnStarted, turnID, "", session.TurnStarted{Provider: "p1", RunnerID: "run-1"})
}

func (b *RowBook) Say(
	scope string,
	messageID string,
	text string,
) {
	b.Add(ledgerrow.KindAssistantText, "T1", scope, message.AssistantText{MessageID: messageID, Index: -1, Text: text})
}

func (b *RowBook) Turns() []domainchat.LedgerTurn {
	b.T.Helper()
	got, err := chatlog.NewReadTurns(b).Turns(b.T.Context(), ReadChat)
	require.NoError(b.T, err)
	return got
}

type FakeThreads struct {
	StubbedPresent map[string]bool
	Err            error
}

func (f FakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	return f.StubbedPresent[threadID], f.Err
}
