package spaceplan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSpacesImpl_WritesProjectsAsSpaces(t *testing.T) {
	written := spacefix.NewRecordedSpaces()

	err := spacefix.RunSpaces(t, testutil.FixtureHome(t), spacefix.SnapshotSource{Home: spacefix.SpacesHome()}, written)
	require.NoError(t, err)

	tests := []struct {
		name string
		id   string
		want space.Space
	}{
		{"keeps id name root emoji and order", "p1", space.Space{
			ID: "p1", Name: "Alpha", Root: "/code/p1", Icon: space.Icon{Emoji: "🚀"},
		}},
		{"keeps the uploaded image version", "p2", space.Space{
			ID: "p2", Name: "Beta", Root: "/code/p2", Order: 1, Icon: space.Icon{HasImage: true, ImageVersion: 3},
		}},
		{"gives a repo outside the project path its own space", "r2", space.Space{
			ID: "r2", Name: "elsewhere", Root: "/srv/elsewhere", Order: 2,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, written.Spaces[tt.id])
		})
	}
	assert.NotContains(t, written.Spaces, "r1")
}
