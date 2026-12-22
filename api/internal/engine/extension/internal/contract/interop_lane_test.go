package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

func TestLaneOf(t *testing.T) {
	tests := []struct {
		name   string
		origin origin.Origin
		want   contract.InteropLane
	}{
		{name: "user", origin: origin.UserOrigin(), want: contract.InteropUserLane},
		{name: "agent", origin: mustOrigin(t, origin.OriginKindAgent, "claude"), want: contract.InteropUserLane},
		{name: "event", origin: mustOrigin(t, origin.OriginKindEvent, "thread.opened"), want: contract.InteropBackgroundLane},
		{name: "page", origin: mustOrigin(t, origin.OriginKindPage, "view"), want: contract.InteropBackgroundLane},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, contract.LaneOf(tt.origin))
		})
	}
}
