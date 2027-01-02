package queue_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
)

type rowsCase struct {
	name string
	rows []row.Row
	err  error
	want []string
	held bool
}

func (c rowsCase) run(
	t *testing.T,
) {
	require.NoError(t, c.err)
	first, err := queue.Add(queue.Message{RequestID: "q1", Text: "first"})
	require.NoError(t, err)
	st := folded(append(first, c.rows...))

	var got []string
	for _, waiting := range st.Queue().Waiting() {
		got = append(got, waiting.RequestID)
	}
	_, held := st.Queue().Held()
	assert.Equal(t, c.want, got)
	assert.Equal(t, c.held, held)
}

func folded(
	rows []row.Row,
) (
	st ledger.State,
) {
	for i, r := range rows {
		r.Seq = int64(i + 1)
		st.Apply(r)
	}
	return st
}

func TestRows_EachStepOfAQueueIsARowTheLedgerTakes(t *testing.T) {
	added, addErr := queue.Add(queue.Message{RequestID: "q2", Text: "second"})
	takenOut, withdrawErr := queue.Withdraw("q1", "")
	held, holdErr := queue.Stop(queue.Hold{Reason: "why"})
	released, releaseErr := queue.Release()
	tests := []rowsCase{
		{name: "added", rows: added, err: addErr, want: []string{"q1", "q2"}},
		{name: "taken out", rows: takenOut, err: withdrawErr},
		{name: "held", rows: held, err: holdErr, want: []string{"q1"}, held: true},
		{name: "released", rows: append(held, released...), err: releaseErr, want: []string{"q1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
