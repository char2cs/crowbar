package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Config struct {
	Binary    engine.Binary
	Builds    map[scenario.HostBuild]engine.Binary
	Version   engine.APIVersion
	Timeouts  engine.Timeouts
	Scratch   string
	Fixtures  string
	Testdata  string
	Artifacts engine.Artifacts
	Resolver  Resolver
	Start     fault.StartFunc
	DiskFull  Mounter
	SlowFS    Mounter
	Launch    Launcher
}
