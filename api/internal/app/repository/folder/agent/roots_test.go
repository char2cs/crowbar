package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.PlacementFolders = (*agent.Roots)(nil)

func TestPlacementFolders_Root(t *testing.T) {
	tests := []struct {
		name    string
		space   string
		want    string
		wantErr error
	}{
		{"a known space", fixture.Space, fixture.SpaceRoot, nil},
		{"an unknown space", fixture.Other, "", fixture.ErrSpaceGone},
	}
	roots := agent.NewRoots(fixture.Roots{fixture.Space: fixture.SpaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := roots.Root(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
