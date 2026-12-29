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

func TestRefusedThread_JudgesTheRestart(t *testing.T) {
	one := world.Scenario{Thread: "t"}
	create := func(state string) []snapshot.Operation {
		return []snapshot.Operation{{ID: "t", Kind: "thread.create", Thread: "t", State: state}}
	}
	judging.Judge(t, point.RefusedThread, []judging.Judgement{
		{Name: "closed", Scenario: one, Applied: true, Snap: snapshot.Snapshot{Operations: create("cancelled")}},
		{Name: "never recorded", Scenario: one},
		{Name: "left to be tried again", Scenario: one, Intact: snapshot.ErrStuck, Snap: snapshot.Snapshot{Operations: create("lapsed")}},
		{
			Name: "shown all the same", Scenario: one, Applied: true, Intact: point.ErrRefusedShown,
			Snap: snapshot.Snapshot{Operations: create("cancelled"), Threads: []snapshot.Placement{{Thread: "t"}}},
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
