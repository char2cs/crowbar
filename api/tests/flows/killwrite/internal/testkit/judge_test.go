package testkit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestJudge(t *testing.T) {
	one := world.Scenario{Thread: "t"}
	testkit.Judge(t, point.NewThread, []testkit.Judgement{
		{Name: "created", Scenario: one, Applied: true, Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t"}}}},
		{Name: "not created", Scenario: one},
	})
}
