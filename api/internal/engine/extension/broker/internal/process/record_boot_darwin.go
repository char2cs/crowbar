//go:build darwin

package process

import (
	"fmt"

	"golang.org/x/sys/unix"
)

const bootTimeName = "kern.boottime"

func bootID() (
	boot string,
	err error,
) {
	stamp, err := unix.SysctlTimeval(bootTimeName)
	if err != nil {
		return "", fmt.Errorf("process: read boot time: %w", err)
	}
	return fmt.Sprintf(stampLabel, stamp.Sec, stamp.Usec), nil
}
