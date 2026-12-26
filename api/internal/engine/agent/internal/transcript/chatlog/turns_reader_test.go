package chatlog_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

func TestTurnsReader_ReadsEveryPageOfTheLedger(t *testing.T) {
	b := &RowBook{T: t}
	for range 512 {
		b.Add(modelledger.KindMarker, "", "", session.Marker{Kind: marker.Notification})
	}
	b.Open("T1", "past the first page")

	got := b.Turns()

	require.Len(t, got, 1)
	assert.Equal(t, "past the first page", got[0].Text)
}

func TestTurnsReader_WrapsALedgerFailure(t *testing.T) {
	boom := errors.New("boom")
	b := &RowBook{T: t, Err: boom}

	_, err := chatlog.NewReadTurns(b).Turns(t.Context(), ReadChat)

	require.ErrorIs(t, err, boom)
}
