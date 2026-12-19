package extension_test

import (
	"context"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func TestContaining(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(r *rig) error
	}{
		{"an action marks the extension in flight", func(r *rig) error {
			_, err := r.ext.Action(ctx, demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
			return err
		}},
		{"a pulled slot marks the extension in flight", func(r *rig) error {
			_, err := r.ext.Slot(ctx, demoID, "new-thread.footer", []extension.CallContext{inSpaceOne()})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			during := markerSeenDuringCalls(t, r)

			require.NoError(t, tt.call(r))

			require.Equal(t, []domainextension.ID{demoID}, during.IDs)
			after, err := containment.ReadInflightMarker(r.state)
			require.NoError(t, err)
			require.Empty(t, after.IDs)
		})
	}
}

func markerSeenDuringCalls(
	t *testing.T,
	r *rig,
) (
	seen *containment.InflightMarker,
) {
	t.Helper()
	seen = &containment.InflightMarker{}
	r.guest.during = func() {
		marker, err := containment.ReadInflightMarker(r.state)
		require.NoError(t, err)
		*seen = marker
	}
	return seen
}
