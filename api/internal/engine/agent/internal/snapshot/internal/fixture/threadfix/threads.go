package threadfix

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const testEpoch = 1_000

func TestTime() time.Time { return time.Unix(testEpoch, 0).UTC() }

func BoundTo(
	t *testing.T,
	sessions ...[2]string,
) (
	st transcript.AliasLedgerState,
) {
	t.Helper()
	st = transcript.AliasLedgerState{ChatID: "t1"}
	for i, ps := range sessions {
		row, err := ledger.Assign(st, ps[0], ps[1])
		require.NoError(t, err)
		row.Seq, row.At = int64(i+1), TestTime()
		st.Apply(row)
	}
	return st
}
