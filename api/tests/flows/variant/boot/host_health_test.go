package boot_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
)

func TestSessionHealthAsksTheCurrentEngine(t *testing.T) {
	tests := []struct {
		name    string
		health  error
		wantErr error
	}{
		{name: "healthy", health: nil},
		{name: "unhealthy", health: boom.Err, wantErr: boom.Err},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := liverig.NewLiveRig(t)
			rig.Health = tc.health
			ctx := context.Background()
			session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
			require.NoError(t, err)
			require.ErrorIs(t, session.Health.WaitHealthy(ctx), tc.wantErr)
			require.NoError(t, session.Close(ctx))
		})
	}
}
