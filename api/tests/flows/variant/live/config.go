package live

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

type Config struct {
	Binary    engine.Binary
	Builds    map[arrange.HostBuild]engine.Binary
	Version   engine.APIVersion
	Timeouts  engine.Timeouts
	Scratch   string
	Fixtures  string
	Testdata  string
	Artifacts engine.Artifacts
	Resolver  endpoint.Resolver
	Start     fault.StartFunc
	DiskFull  volume.Mounter
	SlowFS    volume.Mounter
	Launch    desk.Launcher
}
