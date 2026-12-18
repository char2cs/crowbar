package extkit_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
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
		{name: "a deletion that succeeds at once", window: caseWindow},
		{name: "a deletion that runs before it succeeds", bug: slowDeleteBug, window: caseWindow},
		{name: "a deletion reported as gone", bug: goneDeleteBug, window: caseWindow},
		{
			name: "a deletion that never settles", bug: stuckDeleteBug,
			window: stuckWindow, wantErr: extkit.ErrEventNotSeen,
		},
		{
			name: "a deletion that fails", bug: failDeleteBug,
			window: caseWindow, wantMessage: "ended failed",
		},
		{
			name: "a deletion the engine refuses", bug: refuseDeleteBug,
			window: caseWindow, wantMessage: "delete space", wantSpaces: true,
		},
		{
			name: "an operations subscription the engine refuses", bug: closeOpsBug,
			window: caseWindow, wantErr: extkit.ErrSubscriptionRefused, wantSpaces: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			subject.Events = []string{"space.opened"}
			window, cancel := context.WithTimeout(ctx, tt.window)
			defer cancel()
			err := session.Redeliver(window, subject)
			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
			case tt.wantMessage != "":
				require.ErrorContains(t, err, tt.wantMessage)
			default:
				require.NoError(t, err)
			}
			require.Equal(t, tt.wantSpaces, len(readWorld(t, session).Spaces) > 0)
		})
	}
}
