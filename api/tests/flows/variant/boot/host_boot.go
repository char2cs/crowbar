package boot

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type HostBoot struct {
	Name    string
	Home    sandbox.Home
	Engine  *domainboot.Host
	Url     string
	Binary  daemon.Binary
	Version daemon.APIVersion
}
