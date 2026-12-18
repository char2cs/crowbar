package point_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit/judging"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestNewThread_JudgesTheRestart(t *testing.T) {
	one := world.Scenario{Thread: "t"}
	judging.Judge(t, point.NewThread, []judging.Judgement{
		{Name: "created", Scenario: one, Applied: true, Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t"}}}},
		{Name: "not created", Scenario: one},
		{
			Name: "created twice", Scenario: one, Applied: true, Intact: snapshot.ErrDuplicate,
			Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t"}, {Thread: "u"}}},
		},
	})
}

func TestNewOwnedThread_JudgesTheRestart(t *testing.T) {
	counted := world.Scenario{Thread: "t", Threads: 1}
	judging.Judge(t, point.NewOwnedThread, []judging.Judgement{
		{Name: "not created", Scenario: counted, Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "a"}}}},
		{
			Name: "created once", Scenario: counted, Applied: true,
			Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "a"}, {Thread: "b"}}},
		},
		{
			Name: "created twice", Scenario: counted, Applied: true, Intact: snapshot.ErrDuplicate,
			Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "a"}, {Thread: "b"}, {Thread: "c"}}},
		},
	})
}
