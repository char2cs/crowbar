package ledgercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
)

func TestRowsOf_KeepsOneKind(t *testing.T) {
	result := chatimport.Result{Rows: []ledgerrow.Row{{Kind: ledgerrow.KindMarker}, {Kind: ledgerrow.KindToolCall}}}

	got := ledgercorpus.RowsOf(result, ledgerrow.KindMarker)
	_, owned := ledgercorpus.Nobody("p", "s")

	require.Len(t, got, 1)
	assert.False(t, owned)
}
