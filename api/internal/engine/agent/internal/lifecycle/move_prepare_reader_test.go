package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

var _ lifecycle.MovePrepares = lifecycle.MovePrepareReader(nil)

func TestMovePrepareReaderPrepareOf(t *testing.T) {
	cases := []struct {
		name string
		move ledger.Move
		want string
	}{
		{"named prepare", ledger.Move{RequestID: "m1", Prepare: "git.branch-out-cut", PrepareOrigin: "user"}, "git.branch-out-cut"},
		{"no prepare", ledger.Move{RequestID: "m2", To: "ws"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, lifecycle.MovePrepareReader(lifecycle.MovePrepareOfLedger).PrepareOf(c.move))
		})
	}
}
