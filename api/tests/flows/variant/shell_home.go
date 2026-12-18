package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type shellHome struct {
	host *fault.Host
	home sandbox.Home
}
