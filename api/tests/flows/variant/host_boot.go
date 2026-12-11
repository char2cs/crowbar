package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type hostBoot struct {
	name    string
	home    engine.Home
	engine  *fault.Host
	url     string
	binary  engine.Binary
	version engine.APIVersion
}
