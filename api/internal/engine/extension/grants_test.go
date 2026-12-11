package extension_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func decision() registry.Decision {
	return registry.Decision{Client: "settings", At: time.Unix(1700000000, 0)}
}

func firstGrant(
	t *testing.T,
	r *rig,
) string {
	t.Helper()
	listed, err := r.ext.Grants(context.Background(), demoID)
	require.NoError(t, err)
	require.NotEmpty(t, listed)
	return listed[0].ID()
}

func TestGrants(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"lists what the package asks for", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			listed, err := r.ext.Grants(t.Context(), demoID)

			require.NoError(t, err)
			require.Len(t, listed, 1)
			require.Equal(t, "net:example.org", string(listed[0].Capability))
		}},
		{"refuses to approve a grant that does not exist", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.Error(t, r.ext.Approve(t.Context(), "demo:process:nothing", decision()))
		}},
		{"refuses to revoke a grant that does not exist", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.Error(t, r.ext.Revoke(t.Context(), "demo:process:nothing", decision()))
		}},
		{"drops the running instances of the extension when a grant is revoked", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			_, err := r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
			require.NoError(t, err)
			grantID := firstGrant(t, r)
			require.NoError(t, r.ext.Approve(t.Context(), grantID, decision()))

			require.NoError(t, r.ext.Revoke(t.Context(), grantID, decision()))

			_, err = r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
			require.NoError(t, err)
			require.Equal(t, 2, r.guest.instances())
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}
