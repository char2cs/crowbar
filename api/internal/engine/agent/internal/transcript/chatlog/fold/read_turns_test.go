package fold_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainchat "github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog/fold"
)

func TestReadsTurnsReadsEveryPageOfTheLedger(t *testing.T) {
	b := &RowBook{T: t}
	for range 512 {
		b.Add(modelledger.KindMarker, "", "", session.Marker{Kind: ledger.MarkerNotification})
	}
	b.Open("T1", "past the first page")

	got := b.Turns()

	require.Len(t, got, 1)
	assert.Equal(t, "past the first page", got[0].Text)
}

func TestReadsTurnsWrapsALedgerFailure(t *testing.T) {
	boom := errors.New("boom")
	b := &RowBook{T: t, Err: boom}

	_, err := fold.NewReadTurns(b).Turns(t.Context(), ReadChat)

	require.ErrorIs(t, err, boom)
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
	b.Add(modelledger.KindUserMessage, turnID, "", prompt.UserMessage{Text: text, Origin: ledger.OriginProvider})
	b.Add(modelledger.KindTurnStarted, turnID, "", session.TurnStarted{Provider: "p1", RunnerID: "run-1"})
}

func (b *RowBook) Say(
	scope string,
	messageID string,
	text string,
) {
	b.Add(ledger.KindAssistantText, "T1", scope, ledger.AssistantText{MessageID: messageID, Index: -1, Text: text})
}

func (b *RowBook) Turns() []domainchat.LedgerTurn {
	b.T.Helper()
	got, err := fold.NewReadTurns(b).Turns(b.T.Context(), ReadChat)
	require.NoError(b.T, err)
	return got
}
