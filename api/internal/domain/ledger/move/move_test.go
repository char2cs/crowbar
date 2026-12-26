package move_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestMove_OpenWhileRequestedOrApplying(t *testing.T) {
	cases := map[string]bool{
		move.Requested: true,
		move.Applying:  true,
		move.Done:      false,
		move.Failed:    false,
		move.Cancelled: false,
	}
	for phase, open := range cases {
		assert.Equal(t, open, move.Move{Phase: phase}.Open(), phase)
	}
}
