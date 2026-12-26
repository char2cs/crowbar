package identity

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

const bootIDPath = "/proc/sys/kernel/random/boot_id"

func BootID() (
	boot string,
	err error,
) {
	data, err := os.ReadFile(bootIDPath)
	if err != nil {
		return "", fmt.Errorf("orphan: read boot id: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

const (
	startTimeField = 19
	statCommEnd    = ")"
)

func startTime(
	pid int,
) (
	start string,
	alive bool,
	err error,
) {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("orphan: read stat of %d: %w", pid, err)
	}
	text := string(data)
	end := strings.LastIndex(text, statCommEnd)
	if end < 0 {
		return "", false, fmt.Errorf("orphan: parse stat of %d: unexpected stat format", pid)
	}
	fields := strings.Fields(text[end+len(statCommEnd):])
	if len(fields) <= startTimeField {
		return "", false, fmt.Errorf("orphan: parse stat of %d: unexpected stat format", pid)
	}
	return fields[startTimeField], true, nil
}
