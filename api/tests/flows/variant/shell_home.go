package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type shellHome struct {
	host *boot.Host
	home sandbox.Home
}
