package lane_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/lane"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestLanes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr []error
	}{
		{name: "two calls each get an instance and a third waits"},
		{name: "a lane that makes the quick call wait for the slow one", mode: "serial", wantErr: []error{lane.ErrLaneBlocked, lane.ErrLaneWait}},
		{name: "a lane that opens the second instance too late", mode: "sluggish", wantErr: []error{lane.ErrLaneWait}},
		{name: "a lane that lets the third call open another instance", mode: "wide", wantErr: []error{lane.ErrLaneOvercommit}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			slow := session.Action{ID: "slow", Origin: session.OriginUser}
			quick := session.Action{ID: "quick", Origin: session.OriginUser}
			err := lane.Lanes(ctx, sess, crowbar.CasesSubject("sample"), slow, quick)
			requireOneOf(t, err, tt.wantErr)
		})
	}
}

func requireOneOf(
	t *testing.T,
	err error,
	wanted []error,
) {
	t.Helper()
	if len(wanted) == 0 {
		require.NoError(t, err)
		return
	}
	isWanted := func(want error) bool { return errors.Is(err, want) }
	require.True(t, slices.ContainsFunc(wanted, isWanted), "%v", err)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
