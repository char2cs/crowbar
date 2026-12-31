package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/agent"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

var _ placement.Names = (*agent.Names)(nil)

func TestNames_PlaceName(t *testing.T) {
	tests := []struct {
		name   string
		thread thread.ID
		folder string
		want   string
	}{
		{"a folder", "t1", Loose, "Loose"},
		{"a folder that only has a key", "t1", "repo", "repo-key"},
		{"the space itself", "t1", "", SpaceName},
		{"a folder that is not there yet", "t1", "reserved", ""},
		{"a thread nobody placed", "ghost", Loose, ""},
	}
	names := Seeded(t, Roots{Space: SpaceRoot}).Agent.Names
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := names.PlaceName(t.Context(), tc.thread, tc.folder)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNames_PlaceNameTellsThatTheSpaceCannotBeRead(t *testing.T) {
	_, err := Seeded(t, Roots{}).Agent.Names.PlaceName(t.Context(), "t1", "")

	require.ErrorIs(t, err, ErrSpaceGone)
}
