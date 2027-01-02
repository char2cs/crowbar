package feed

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func calls(
	t *testing.T,
	upto int,
) (
	rows []ledger.Row,
) {
	t.Helper()
	for seq := upto; seq > 0; seq-- {
		row, err := ledger.NewRow(ledger.KindToolCall, "T1", "", session.ToolCall{
			ToolID: strconv.Itoa(seq), Phase: session.ToolPost,
		})
		require.NoError(t, err)
		row.Seq = int64(seq)
		rows = append(rows, row)
	}
	return rows
}

func TestWalk_CountsOnPastWhatItCanCarry(t *testing.T) {
	rows := calls(t, 9)
	trail := ledger.State{}.OpenTrail()
	trail.Follow(rows[0])
	back := &walk{trail: trail, run: ledger.RunBefore(rows[:1]), budget: 1}

	back.take(rows[:5])
	assert.True(t, back.goesOn(), "the beginning of the run was not seen yet")
	back.take(rows[5:])

	assert.Empty(t, back.carried())
	assert.Equal(t, int64(8), back.run.Earlier().Steps)
}
