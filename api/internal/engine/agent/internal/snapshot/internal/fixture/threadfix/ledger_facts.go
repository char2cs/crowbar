package threadfix

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func Appended(
	t *testing.T,
	st *transcript.AliasLedgerState,
	kind ledger.Kind,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, "", "", body)
	require.NoError(t, err)
	row.Seq, row.At = st.Head()+1, TestTime()
	st.Apply(row)
}
