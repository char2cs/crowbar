package retire_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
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
			name: "a deletion that never settles", bug: model.StuckDeleteBug,
			window: fake.StuckWindow, wantErr: stream.ErrEventNotSeen,
		},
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
