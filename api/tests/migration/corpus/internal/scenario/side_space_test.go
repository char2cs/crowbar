package scenario_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestSideSpacesHoldTheirShapes(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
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
	names := probe.Texts(t, probe.StateFile(home, "view.db"), "SELECT name FROM projects ORDER BY name")
	require.Contains(t, names, "scratch")
	require.Contains(t, names, "retiring")
}
