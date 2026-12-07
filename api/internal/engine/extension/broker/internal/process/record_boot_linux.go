//go:build linux

package process

import (
	"fmt"
	"os"
	"strings"
)

const bootIDPath = "/proc/sys/kernel/random/boot_id"

func bootID() (
	boot string,
	err error,
) {
	data, err := os.ReadFile(bootIDPath)
	if err != nil {
		return "", fmt.Errorf("process: read boot id: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}
