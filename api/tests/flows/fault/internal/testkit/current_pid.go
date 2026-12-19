package testkit

import (
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

func CurrentPID(
	host *boot.Host,
) int {
	current, err := host.Current()
	if err != nil {
		return 0
	}
	return current.PID()
}
