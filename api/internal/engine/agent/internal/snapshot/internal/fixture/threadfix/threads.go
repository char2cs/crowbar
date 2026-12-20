package threadfix

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"
)

const testEpoch = 1_000

func TestTime() time.Time { return time.Unix(testEpoch, 0).UTC() }

func BoundTo(
	t *testing.T,
	sessions ...[2]string,
) (
	st ledger.State,
) {
	t.Helper()
	st = ledger.State{ChatID: "t1"}
	for i, ps := range sessions {
		row, err := session.Assign(st, ps[0], ps[1])
		require.NoError(t, err)
		row.Seq, row.At = int64(i+1), TestTime()
		st.Apply(row)
	}
	return st
}
