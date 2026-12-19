package transcript_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/chat"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const readChat = "chat-1"

type rowBook struct {
	t    *testing.T
	rows []ledger.Row
	err  error
}

func (b *rowBook) Read(
	_ context.Context,
	_ string,
	afterSeq int64,
	limit int,
) (
	page []ledger.Row,
	err error,
) {
	if b.err != nil {
		return nil, b.err
	}
	for _, r := range b.rows {
		if r.Seq > afterSeq && len(page) < limit {
			page = append(page, r)
		}
	}
	return page, nil
}

func (b *rowBook) View(
	context.Context,
	string,
	func(ledger.State) error,
) error {
	return nil
}

func (b *rowBook) Watch(
	context.Context,
	string,
) (
	ledger.State,
	<-chan struct{},
	error,
) {
	return ledger.State{}, nil, nil
}

func (b *rowBook) add(
	kind ledger.Kind,
	turnID string,
	scope string,
	body any,
) {
	b.t.Helper()
	r, err := ledger.NewRow(kind, turnID, scope, body)
	require.NoError(b.t, err)
	r.ChatID, r.Seq = readChat, int64(len(b.rows)+1)
	r.At = time.Unix(1_700_000_000+r.Seq, 0).UTC()
	b.rows = append(b.rows, r)
}

func (b *rowBook) open(
	turnID string,
	text string,
) {
	b.add(ledger.KindUserMessage, turnID, "", ledger.UserMessage{Text: text, Origin: ledger.OriginProvider})
	b.add(ledger.KindTurnStarted, turnID, "", ledger.TurnStarted{Provider: "p1", RunnerID: "run-1"})
}

func (b *rowBook) say(
	scope string,
	messageID string,
	text string,
) {
	b.add(ledger.KindAssistantText, "T1", scope, ledger.AssistantText{MessageID: messageID, Index: -1, Text: text})
}

func (b *rowBook) turns() []chat.LedgerTurn {
	b.t.Helper()
	got, err := transcript.NewReadTurns(b).Turns(b.t.Context(), readChat)
	require.NoError(b.t, err)
	return got
}

func TestReadsTurnsReadsEveryPageOfTheLedger(t *testing.T) {
	b := &rowBook{t: t}
	for range 512 {
		b.add(ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerNotification})
	}
	b.open("T1", "past the first page")

	got := b.turns()

	require.Len(t, got, 1)
	assert.Equal(t, "past the first page", got[0].Text)
}

func TestReadsTurnsWrapsALedgerFailure(t *testing.T) {
	boom := errors.New("boom")
	b := &rowBook{t: t, err: boom}

	_, err := transcript.NewReadTurns(b).Turns(t.Context(), readChat)

	require.ErrorIs(t, err, boom)
}
