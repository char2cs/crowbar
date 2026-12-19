package boot

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type HostBoot struct {
	Name    string
	Home    engine.Home
	Engine  *fault.Host
	Url     string
	Binary  engine.Binary
	Version engine.APIVersion
}
