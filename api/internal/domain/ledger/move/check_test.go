package move_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		body move.Move
		ok   bool
	}{
		{"a requested move with its target", move.Move{Phase: move.Requested, RequestID: "m1", To: "c2"}, true},
		{"an applying move with its target", move.Move{Phase: move.Applying, RequestID: "m1", To: "c2"}, true},
		{"a done move without a target", move.Move{Phase: move.Done, RequestID: "m1"}, true},
		{"a requested move to the space root", move.Move{Phase: move.Requested, RequestID: "m1"}, true},
		{"an applying move to the space root", move.Move{Phase: move.Applying, RequestID: "m1"}, true},
		{"an unknown phase", move.Move{Phase: "wander", RequestID: "m1", To: "c2"}, false},
		{"a move without its request", move.Move{Phase: move.Done}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(row.KindMove, "", "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, move.Check(entry) == nil)
		})
	}
}
