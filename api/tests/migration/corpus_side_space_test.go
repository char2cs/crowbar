package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSideSpacesHoldTheirShapes(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"deleting space", counts.DeletingSpaces, 1},
		{"unplaced chat", counts.Unplaced, 1},
		{"dropped orphan", counts.DroppedOrphans, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.got)
		})
	}
	names := texts(t, stateFile(home, "view.db"), "SELECT name FROM projects ORDER BY name")
	require.Contains(t, names, "scratch")
	require.Contains(t, names, "retiring")
}
