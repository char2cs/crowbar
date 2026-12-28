package seat_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
)

func TestMember_ClaimMarksBusyAndReleasesTheParkedWaiter(t *testing.T) {
	tests := []struct {
		name   string
		parked chan struct{}
	}{
		{name: "not parked"},
		{name: "parked", parked: make(chan struct{})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			member := &seat.Member{Parked: tt.parked}

			member.Grant("diff")

			require.True(t, member.Busy)
			require.Nil(t, member.Parked)
			requireClosed(t, tt.parked)
		})
	}
}

func TestMember_GrantHandsAFreedMemberToTheNextKind(t *testing.T) {
	member := &seat.Member{Kind: "diff"}

	member.Grant("status")

	require.True(t, member.Busy)
	require.Equal(t, "status", member.Kind)
}

func requireClosed(
	t *testing.T,
	parked chan struct{},
) {
	t.Helper()
	if parked == nil {
		return
	}
	_, open := <-parked
	require.False(t, open)
}
