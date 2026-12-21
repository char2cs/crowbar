package spacehost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/spacehost"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestSpacesWireCarriesIdentityNameAndRoot(t *testing.T) {
	tests := []struct {
		name   string
		stored space.Space
		want   wittypes.SpaceInfo
	}{
		{
			name:   "icon and order stay out of the wire form",
			stored: space.Space{ID: "s", Name: "Space", Root: "/r", Order: 4, Icon: space.Icon{Emoji: "x"}},
			want:   wittypes.SpaceInfo{Id: "s", Name: "Space", Root: "/r"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.spaces = []space.Space{tt.stored}

			result, err := spacehost.NewSpaces(spaceReader{world: w}).Get(context.Background(), tt.stored.ID)

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}
