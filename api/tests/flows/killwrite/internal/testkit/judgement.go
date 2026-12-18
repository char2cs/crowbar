package testkit

import (
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

type Judgement struct {
	Name     string
	Scenario world.Scenario
	Snap     snapshot.Snapshot
	Applied  bool
	Intact   error
}
