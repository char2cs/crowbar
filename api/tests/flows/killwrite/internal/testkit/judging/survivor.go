package judging

import (
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func Survivor() (
	world.Scenario,
	[]snapshot.Folder,
	[]snapshot.Placement,
	[]snapshot.Record,
) {
	return world.Scenario{Thread: "t"},
		[]snapshot.Folder{{ID: "f", Owner: "x"}},
		[]snapshot.Placement{{Thread: "t", Folder: "f"}},
		[]snapshot.Record{{ID: "t"}}
}
