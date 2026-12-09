package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type shellHome struct {
	host *fault.Host
	home engine.Home
}
