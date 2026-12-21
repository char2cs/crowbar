package fold_test

import (
	"errors"
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog/fold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/foldfix"
)

func TestReadsTurnsReadsEveryPageOfTheLedger(t *testing.T) {
	b := &foldfix.RowBook{T: t}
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
	b := &foldfix.RowBook{T: t, Err: boom}

	_, err := fold.NewReadTurns(b).Turns(t.Context(), foldfix.ReadChat)

	require.ErrorIs(t, err, boom)
}
