package extension_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestProviderRouter(t *testing.T) {
	tests := []struct {
		name       string
		lane       contract.InteropLane
		prepare    func(t *testing.T, r *rig)
		wantErr    error
		wantResult string
		wantServed int
	}{
		{"serves on the user lane", contract.InteropUserLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, nil, "{}", 1},
		{"serves on the background lane", contract.InteropBackgroundLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, nil, "{}", 1},
		{"refuses a provider that is off", contract.InteropUserLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, model.ErrUnavailable, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			result, err := extension.NewProviders(r.ext).Serve(
				context.Background(), demoID, tt.lane, "demo.iface", "fn", "{}", model.Context{Origin: origin.User()}, contract.ContextChain{},
			)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantResult, result)
			require.Len(t, r.guest.called("serve"), tt.wantServed)
		})
	}
}
