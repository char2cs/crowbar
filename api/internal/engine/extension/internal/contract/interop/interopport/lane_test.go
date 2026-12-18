package interopport_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
)

func TestLaneOf(t *testing.T) {
	tests := []struct {
		name   string
		origin domain.Origin
		want   interopport.Lane
	}{
		{name: "user", origin: domain.UserOrigin(), want: interopport.UserLane},
		{name: "agent", origin: scopetest.MustOrigin(t, domain.OriginKindAgent, "claude"), want: interopport.UserLane},
		{name: "event", origin: scopetest.MustOrigin(t, domain.OriginKindEvent, "thread.opened"), want: interopport.BackgroundLane},
		{name: "page", origin: scopetest.MustOrigin(t, domain.OriginKindPage, "view"), want: interopport.BackgroundLane},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, interopport.LaneOf(tt.origin))
		})
	}
}
