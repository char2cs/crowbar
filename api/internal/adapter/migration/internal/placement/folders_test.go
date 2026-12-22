package placement_test

import (
	"slices"
	"testing"

	placementspace "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/space"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSpacesImpl_WritesUserFoldersWithTheirPlace(t *testing.T) {
	written := spacecorpus.NewRecordedSpaces()

	err := RunSpaces(t, testutil.FixtureHome(t), spacecorpus.SnapshotSource{Home: spacecorpus.SpacesHome()}, written)
	require.NoError(t, err)

	tests := []struct {
		name   string
		id     string
		space  string
		parent string
		order  int
		label  string
	}{
		{"a home folder sits at the space root", "f1", "p1", "", 4, "Docs"},
		{"a nested folder keeps its parent and order", "f2", "p1", "f1", 2, "Specs"},
		{"a repo scoped folder moves with its repo's space, whose root is the repo", "f3", "r2", "", 0, "Notes"},
		{"a folder with a missing parent is hung at the root", "f4", "p2", "", 7, "Strays"},
		{"an unknown shape becomes a user folder at the root", "w1", "p1", "", 3, "Board"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := written.Folders[tt.id]
			assert.Equal(t, tt.space, got.Space)
			assert.Equal(t, tt.parent, got.Parent)
			assert.Equal(t, tt.order, got.Order)
			assert.Equal(t, tt.label, got.Style.Label)
			assert.True(t, got.Owner().IsUser())
		})
	}
	assert.NotContains(t, written.Folders, "r1")
	assert.Less(t, slices.Index(written.Puts, "folder:f1"), slices.Index(written.Puts, "folder:f2"))
}

func RunSpaces(
	t *testing.T,
	h home.Home,
	source spacecorpus.SnapshotSource,
	destination placementspace.Destination,
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.SpacesStep: placementspace.Impl(source, destination),
	})
}
