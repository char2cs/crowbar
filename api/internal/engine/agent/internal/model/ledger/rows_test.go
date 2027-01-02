package ledger_test

import (
	"testing"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type body struct {
	Text string `json:"text"`
}

func TestNewRow_BuildsTheSameRowAsTheDomain(t *testing.T) {
	want, wantErr := ledgerrow.NewRow(ledgerrow.KindMarker, "T-1", "scope", body{Text: "hello"})

	got, err := modelledger.NewRow(ledgerrow.KindMarker, "T-1", "scope", body{Text: "hello"})

	require.NoError(t, wantErr)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestDecodeBody_ReadsTheBodyOfARow(t *testing.T) {
	row, err := modelledger.NewRow(ledgerrow.KindMarker, "", "", body{Text: "hello"})
	require.NoError(t, err)

	got, err := modelledger.DecodeBody[body](row)

	require.NoError(t, err)
	assert.Equal(t, body{Text: "hello"}, got)
}

func TestPreview_TrimsARowTheWayTheDomainDoes(t *testing.T) {
	row, err := modelledger.NewRow(ledgerrow.KindMarker, "", "", body{Text: "hello"})
	require.NoError(t, err)

	caps := modelledger.PreviewCaps{Detail: 4}
	assert.Equal(t, ledgerrow.Preview(row, caps), modelledger.Preview(row, caps))
}
