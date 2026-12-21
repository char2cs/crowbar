package ledger_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type body struct {
	Text string `json:"text"`
}

func TestNewRow_BuildsTheSameRowAsTheDomain(t *testing.T) {
	want, wantErr := ledger.NewRow(ledger.KindMarker, "T-1", "scope", body{Text: "hello"})

	got, err := modelledger.NewRow(ledger.KindMarker, "T-1", "scope", body{Text: "hello"})

	require.NoError(t, wantErr)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestDecodeBody_ReadsTheBodyOfARow(t *testing.T) {
	row, err := modelledger.NewRow(ledger.KindMarker, "", "", body{Text: "hello"})
	require.NoError(t, err)

	got, err := modelledger.DecodeBody[body](row)

	require.NoError(t, err)
	assert.Equal(t, body{Text: "hello"}, got)
}

func TestPreview_TrimsARowTheWayTheDomainDoes(t *testing.T) {
	row, err := modelledger.NewRow(ledger.KindMarker, "", "", body{Text: "hello"})
	require.NoError(t, err)

	assert.Equal(t, ledger.Preview(row, 4), modelledger.Preview(row, 4))
}
