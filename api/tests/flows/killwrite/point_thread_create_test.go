package killwrite_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestNewThread_JudgesTheRestart(t *testing.T) {
	one := killwrite.Scenario{Thread: "t"}
	judge(t, killwrite.PointNewThread, []judgement{
		{name: "created", scenario: one, applied: true, snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t"}}}},
		{name: "not created", scenario: one},
		{
			name: "created twice", scenario: one, applied: true, intact: killwrite.ErrDuplicate,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t"}, {Thread: "u"}}},
		},
	})
}

func TestNewOwnedThread_JudgesTheRestart(t *testing.T) {
	counted := killwrite.Scenario{Thread: "t", Threads: 1}
	judge(t, killwrite.PointNewOwnedThread, []judgement{
		{name: "not created", scenario: counted, snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "a"}}}},
		{
			name: "created once", scenario: counted, applied: true,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "a"}, {Thread: "b"}}},
		},
		{
			name: "created twice", scenario: counted, applied: true, intact: killwrite.ErrDuplicate,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "a"}, {Thread: "b"}, {Thread: "c"}}},
		},
	})
}
