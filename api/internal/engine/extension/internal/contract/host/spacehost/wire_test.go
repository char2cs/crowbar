package spacehost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestSpacesWireCarriesIdentityNameAndRoot(t *testing.T) {
	tests := []struct {
		name   string
		stored space.Space
		want   runtime.SpaceInfo
	}{
		{
			name:   "icon and order stay out of the wire form",
			stored: space.Space{ID: "s", Name: "Space", Root: "/r", Order: 4, Icon: space.Icon{Emoji: "x"}},
			want:   runtime.SpaceInfo{Id: "s", Name: "Space", Root: "/r"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld()
			w.Spaces = []space.Space{tt.stored}

			result, err := spacehost.New(foldertest.SpaceReader{World: w}).Get(context.Background(), tt.stored.ID)

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}
