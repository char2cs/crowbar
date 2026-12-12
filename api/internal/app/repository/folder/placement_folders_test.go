package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.PlacementFolders = (*folder.PlacementFolders)(nil)

func TestPlacementFolders_Root(t *testing.T) {
	tests := []struct {
		name    string
		space   string
		want    string
		wantErr error
	}{
		{"a known space", space, spaceRoot, nil},
		{"an unknown space", other, "", errSpaceGone},
	}
	roots := folder.NewPlacementFolders(fakeRoots{space: spaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := roots.Root(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
