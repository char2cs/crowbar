package move_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestWithdrawal_ConcernsTheMoveItNamesOrWhicheverWaits(t *testing.T) {
	cases := map[string]bool{"": true, "m1": true, "m2": false}
	for request, concerns := range cases {
		assert.Equal(t, concerns, move.Withdrawal{RequestID: request}.Concerns(move.Move{RequestID: "m1"}), request)
	}
}
