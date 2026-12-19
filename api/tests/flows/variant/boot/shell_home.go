package boot

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type ShellHome struct {
	Host *domainboot.Host
	Home sandbox.Home
}
