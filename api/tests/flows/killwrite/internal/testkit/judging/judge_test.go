package judging_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit/judging"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestJudge(t *testing.T) {
	one := world.Scenario{Thread: "t"}
	judging.Judge(t, point.NewThread, []judging.Judgement{
		{Name: "created", Scenario: one, Applied: true, Snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t"}}}},
		{Name: "not created", Scenario: one},
	})
}
