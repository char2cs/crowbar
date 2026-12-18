package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestProviderRouter(t *testing.T) {
	tests := []struct {
		name       string
		lane       interopport.Lane
		prepare    func(t *testing.T, r *rig)
		wantErr    error
		wantResult string
		wantServed int
	}{
		{"serves on the user lane", interopport.UserLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, nil, "{}", 1},
		{"serves on the background lane", interopport.BackgroundLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, nil, "{}", 1},
		{"refuses a provider that is off", interopport.UserLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, fault.ErrUnavailable, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			result, err := extension.NewProviders(r.ext).Serve(
				context.Background(), demoID, tt.lane, "demo.iface", "fn", "{}", model.Context{Origin: domain.UserOrigin()}, scope.Chain{},
			)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantResult, result)
			require.Len(t, r.guest.called("serve"), tt.wantServed)
		})
	}
}
