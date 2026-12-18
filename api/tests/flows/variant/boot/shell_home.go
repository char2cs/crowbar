package boot

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type ShellHome struct {
	Host *fault.Host
	Home engine.Home
}
