package point_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit/judging"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestThreadMove_JudgesTheRestart(t *testing.T) {
	moved := world.Scenario{Thread: "t", Source: "a", Target: "b"}
	judging.Judge(t, point.ThreadMove, []judging.Judgement{
		{Name: "moved", Scenario: moved, Applied: true, Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t", Folder: "b"}}}},
		{Name: "left in its source", Scenario: moved, Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t", Folder: "a"}}}},
		{
			Name: "in a third folder", Scenario: moved, Intact: point.ErrHalfMoved,
			Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t", Folder: "c"}}},
		},
		{Name: "lost", Scenario: moved, Applied: false, Intact: world.ErrNoThread},
	})
}

func TestDeletePending_JudgesTheRestart(t *testing.T) {
	pending := world.Scenario{Thread: "t"}
	placed := []snapshot.Placement{{Thread: "t"}}
	recorded := []snapshot.Record{{ID: "t"}}
	judging.Judge(t, point.DeletePending, []judging.Judgement{
		{Name: "deleted whole", Scenario: pending, Applied: true},
		{Name: "kept whole", Scenario: pending, Snap: snapshot.Snapshot{Threads: placed, Records: recorded}},
		{
			Name: "placement gone, record left", Scenario: pending, Applied: true, Intact: point.ErrHalfDeleted,
			Snap: snapshot.Snapshot{Records: recorded},
		},
		{
			Name: "record gone, placement left", Scenario: pending, Intact: point.ErrHalfDeleted,
			Snap: snapshot.Snapshot{Threads: placed},
		},
	})
}

func TestThreadChange_RunsAgainstADaemon(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		point string
		flag  string
		want  error
	}{
		{name: "a torn move", point: point.ThreadMove, flag: serving.Torn, want: world.ErrNoThread},
		{name: "a torn delete", point: point.DeletePending, flag: serving.Torn, want: point.ErrHalfDeleted},
		{name: "a thread already running", point: point.DeletePending, flag: serving.Live, want: world.ErrNotPending},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, testkit.RunPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}
