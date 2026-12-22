package fault_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestKillAt(t *testing.T) {
	refused := errors.New("refused before the write")
	tests := []struct {
		name       string
		act        bool
		triggerErr error
		wantKilled bool
	}{
		{name: "the trigger reaches the armed fact", act: true, wantKilled: true},
		{name: "the trigger never reaches the armed fact"},
		{name: "a failing trigger that writes nothing is not a kill", triggerErr: refused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess := crowbar.OpenSession(t)
			killed, err := fault.KillAt(ctx, sess, fault.FactFolderChanged, func(inner context.Context) error {
				if !tt.act {
					return tt.triggerErr
				}
				_, actErr := sess.Act(inner, "sample", session.Action{ID: "ping", Origin: session.OriginUser})
				return actErr
			})
			require.NoError(t, err)
			require.Equal(t, tt.wantKilled, killed)
			_, err = sess.Status(ctx, "sample")
			require.NoError(t, err)
		})
	}
}
