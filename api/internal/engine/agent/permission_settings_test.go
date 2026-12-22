package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPermissionSettings_DefaultSeedsNewThreadsFromTheStoredLevel(t *testing.T) {
	tests := []struct {
		name   string
		stored string
		want   string
	}{
		{"nothing stored", "", "full-auto"},
		{"a stored default", "trusted", "trusted"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, worldDefaulting(t, tc.stored).create(t, "t1").PermissionLevel)
		})
	}
}

func worldDefaulting(
	t *testing.T,
	stored string,
) world {
	t.Helper()
	w := newWorld(t)
	if stored != "" {
		w.defaults.rows[permission.PermissionDefaultLevelKey] = permission.PermissionDefault{
			ID: permission.PermissionDefaultLevelKey, Level: stored,
		}
	}
	return w
}

func TestPermissionSettings_LevelsOfAnUnknownProviderRefuseTheChange(t *testing.T) {
	w := newWorld(t)
	record, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: "no-such-provider", Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)

	err = w.agent.Threads().SetPermissionLevel(t.Context(), record.ID, "trusted")

	require.Error(t, err)
}
