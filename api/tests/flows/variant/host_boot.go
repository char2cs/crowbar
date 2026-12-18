package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type hostBoot struct {
	name    string
	home    sandbox.Home
	engine  *boot.Host
	url     string
	binary  daemon.Binary
	version daemon.APIVersion
}
