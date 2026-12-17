package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestPoints_NameEveryDurableWriteOfTheList(t *testing.T) {
	var names []string
	for _, point := range killwrite.Points(killwrite.Config{}) {
		names = append(names, point.Name)
	}
	require.ElementsMatch(t, []string{
		"new thread",
		"new thread, owner upsert to move",
		"delete of a pending thread, delete to cancel",
		"branch-out",
		"thread move",
		"Delete Space",
		"Delete Repo",
		"Discard",
		"migrate",
		"install",
		"update",
		"disable",
		"uninstall",
	}, names)
}

type judgement struct {
	name     string
	scenario killwrite.Scenario
	snap     killwrite.Snapshot
	applied  bool
	intact   error
}

func judge(
	t *testing.T,
	point string,
	tests []judgement,
) {
	t.Helper()
	config := killwrite.Config{
		Subject: extkit.RerunSubject{ID: "x", Version: "1"},
		Update:  extkit.RerunSubject{ID: "x", Version: "2"},
		Migrate: extkit.RerunSubject{ID: "x", Version: "3"},
	}
	var found killwrite.Point
	for _, candidate := range killwrite.Points(config) {
		if candidate.Name == point {
			found = candidate
		}
	}
	require.Equal(t, point, found.Name)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.applied, found.Applied(tc.scenario, tc.snap))
			err := found.Intact(tc.scenario, tc.snap)
			if tc.intact == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.intact)
		})
	}
}
