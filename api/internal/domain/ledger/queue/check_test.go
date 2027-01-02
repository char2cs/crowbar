package queue_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type checkCase struct {
	name    string
	row     row.Row
	wantErr error
}

func (c checkCase) run(
	t *testing.T,
) {
	require.ErrorIs(t, queue.Check(c.row), c.wantErr)
}

func TestCheck_RefusesARowThatSaysTooLittle(t *testing.T) {
	tests := []checkCase{
		{name: "a message", row: queued(t, "a")},
		{name: "a message without a request", row: queued(t, ""), wantErr: row.ErrMalformed},
		{name: "a hold", row: held(t, "")},
		{name: "a hold in no known phase", row: rowOf(t, row.KindQueue, queue.Hold{Phase: "later"}), wantErr: row.ErrMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
