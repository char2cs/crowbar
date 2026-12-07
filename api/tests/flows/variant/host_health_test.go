package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestSessionHealthAsksTheCurrentEngine(t *testing.T) {
	tests := []struct {
		name    string
		health  error
		wantErr error
	}{
		{name: "healthy", health: nil},
		{name: "unhealthy", health: errBoom, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newLiveRig(t)
			rig.health = tc.health
			ctx := context.Background()
			session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
			require.NoError(t, err)
			require.ErrorIs(t, session.Health.WaitHealthy(ctx), tc.wantErr)
			require.NoError(t, session.Close(ctx))
		})
	}
}
