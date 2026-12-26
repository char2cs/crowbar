package live

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

type Config struct {
	Binary    daemon.Binary
	Builds    map[arrange.HostBuild]daemon.Binary
	Version   daemon.APIVersion
	Timeouts  engine.Timeouts
	Scratch   string
	Fixtures  string
	Testdata  string
	Artifacts stage.Artifacts
	Resolver  endpoint.Resolver
	Start     boot.StartFunc
	DiskFull  volume.Mounter
	SlowFS    volume.Mounter
	Launch    desk.Launcher
	WarmCache bool
}
