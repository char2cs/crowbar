package retire_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/retire"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/stream"
)

func TestRedeliverRetiresTheSpacesItOpened(t *testing.T) {
	tests := []struct {
		name        string
		bug         string
		window      time.Duration
		wantErr     error
		wantMessage string
		wantSpaces  bool
	}{
		{name: "a deletion that succeeds at once", window: fake.CaseWindow},
		{name: "a deletion that runs before it succeeds", bug: model.SlowDeleteBug, window: fake.CaseWindow},
		{name: "a deletion reported as gone", bug: model.GoneDeleteBug, window: fake.CaseWindow},
		{
			name: "a deletion that fails", bug: model.FailDeleteBug,
			window: fake.CaseWindow, wantMessage: "ended failed",
		},
		{
			name: "a deletion the engine refuses", bug: model.RefuseDeleteBug,
			window: fake.CaseWindow, wantMessage: "delete space", wantSpaces: true,
		},
		{
			name: "an operations subscription the engine refuses", bug: model.CloseOpsBug,
			window: fake.CaseWindow, wantErr: stream.ErrSubscriptionRefused, wantSpaces: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, tt.bug)
			subj.Events = []string{"space.opened"}
			window, cancel := context.WithTimeout(ctx, tt.window)
			defer cancel()
			requireRedeliverOutcome(t, redeliver.Redeliver(window, sess, subj), tt.wantErr, tt.wantMessage)
			require.Equal(t, tt.wantSpaces, len(model.ReadState(t, sess).Spaces) > 0)
		})
	}
}

func TestRetiring(t *testing.T) {
	failed := errors.New("run failed")
	tests := []struct {
		name   string
		runErr error
	}{
		{name: "closes only the spaces its run opened"},
		{name: "closes them after a failing run too", runErr: failed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, _ := fake.Subject(t, "")
			kept, err := space.CreateSpace(ctx, sess)
			require.NoError(t, err)
			err = retire.Retiring(ctx, sess, opening(ctx, sess, tt.runErr))
			require.ErrorIs(t, err, tt.runErr)
			held, err := retire.SpaceIDs(ctx, sess)
			require.NoError(t, err)
			require.Equal(t, []string{kept}, held)
		})
	}
}

func TestRetiringADeletionThatNeverSettles(t *testing.T) {
	ctx, sess, _ := fake.Subject(t, model.StuckDeleteBug)
	window, cancel := context.WithTimeout(ctx, fake.StuckWindow)
	defer cancel()

	err := retire.Retiring(window, sess, opening(ctx, sess, nil))

	require.ErrorIs(t, err, stream.ErrEventNotSeen)
}

func opening(
	ctx context.Context,
	sess *session.Session,
	runErr error,
) func() error {
	return func() error {
		_, err := space.CreateSpace(ctx, sess)
		return errors.Join(err, runErr)
	}
}

func requireRedeliverOutcome(
	t *testing.T,
	err error,
	wantErr error,
	wantMessage string,
) {
	t.Helper()
	switch {
	case wantErr != nil:
		require.ErrorIs(t, err, wantErr)
	case wantMessage != "":
		require.ErrorContains(t, err, wantMessage)
	default:
		require.NoError(t, err)
	}
}

func TestMain(m *testing.M) {
	world.Main(m)
}
