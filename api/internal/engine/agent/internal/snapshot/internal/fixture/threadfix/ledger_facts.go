package threadfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"
)

func Appended(
	t *testing.T,
	st *ledger.State,
	kind ledger.Kind,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, "", "", body)
	require.NoError(t, err)
	row.Seq, row.At = st.Head()+1, TestTime()
	st.Apply(row)
}
