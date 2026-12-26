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
	tests := []struct {
		name       string
		trigger    func(*session.Session) func(context.Context) error
		wantKilled bool
	}{
		{name: "the trigger reaches the armed fact", trigger: acting("ping"), wantKilled: true},
		{name: "work the trigger left behind reaches the armed fact", trigger: acting(crowbar.LaterAction), wantKilled: true},
		{name: "the trigger never reaches the armed fact", trigger: returning(nil)},
		{name: "a failing trigger that writes nothing is not a kill", trigger: returning(errors.New("refused before the write"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess := crowbar.OpenSession(t)
			killed, err := fault.KillAt(ctx, sess, fault.FactFolderChanged, tt.trigger(sess))
			require.NoError(t, err)
			require.Equal(t, tt.wantKilled, killed)
			_, err = sess.Status(ctx, "sample")
			require.NoError(t, err)
		})
	}
}

func acting(
	id string,
) func(*session.Session) func(context.Context) error {
	return func(sess *session.Session) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := sess.Act(ctx, "sample", session.Action{ID: id, Origin: session.OriginUser})
			return err
		}
	}
}

func returning(
	err error,
) func(*session.Session) func(context.Context) error {
	return func(*session.Session) func(context.Context) error {
		return func(context.Context) error { return err }
	}
}
