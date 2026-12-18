package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Config struct {
	Binary    daemon.Binary
	Builds    map[scenario.HostBuild]daemon.Binary
	Version   daemon.APIVersion
	Timeouts  engine.Timeouts
	Scratch   string
	Fixtures  string
	Testdata  string
	Artifacts stage.Artifacts
	Resolver  Resolver
	Start     boot.StartFunc
	DiskFull  Mounter
	SlowFS    Mounter
	Launch    Launcher
}
