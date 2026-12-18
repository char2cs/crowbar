package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
)

func TestThreadMove_JudgesTheRestart(t *testing.T) {
	moved := killwrite.Scenario{Thread: "t", Source: "a", Target: "b"}
	judge(t, killwrite.PointThreadMove, []judgement{
		{name: "moved", scenario: moved, applied: true, snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "b"}}}},
		{name: "left in its source", scenario: moved, snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "a"}}}},
		{
			name: "in a third folder", scenario: moved, intact: killwrite.ErrHalfMoved,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "c"}}},
		},
		{name: "lost", scenario: moved, applied: false, intact: killwrite.ErrNoThread},
	})
}

func TestDeletePending_JudgesTheRestart(t *testing.T) {
	pending := killwrite.Scenario{Thread: "t"}
	placed := []killwrite.Placement{{Thread: "t"}}
	recorded := []killwrite.Record{{ID: "t"}}
	judge(t, killwrite.PointDeletePending, []judgement{
		{name: "deleted whole", scenario: pending, applied: true},
		{name: "kept whole", scenario: pending, snap: killwrite.Snapshot{Threads: placed, Records: recorded}},
		{
			name: "placement gone, record left", scenario: pending, applied: true, intact: killwrite.ErrHalfDeleted,
			snap: killwrite.Snapshot{Records: recorded},
		},
		{
			name: "record gone, placement left", scenario: pending, intact: killwrite.ErrHalfDeleted,
			snap: killwrite.Snapshot{Threads: placed},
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
		{name: "a torn move", point: killwrite.PointThreadMove, flag: behaviour.FlagTorn, want: killwrite.ErrNoThread},
		{name: "a torn delete", point: killwrite.PointDeletePending, flag: behaviour.FlagTorn, want: killwrite.ErrHalfDeleted},
		{name: "a thread already running", point: killwrite.PointDeletePending, flag: behaviour.FlagLive, want: killwrite.ErrNotPending},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, runPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}
