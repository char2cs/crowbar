package identity

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"syscall"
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
	StateField     = 0
	ParentField    = 1
	SessionField   = 3
	StartTimeField = 19
	statCommEnd    = ")"
)

func startTime(
	pid int,
) (
	start string,
	alive bool,
	err error,
) {
	fields, alive, err := Stat(pid)
	if err != nil || !alive {
		return "", false, err
	}
	return fields[StartTimeField], true, nil
}

func Stat(
	pid int,
) (
	fields []string,
	alive bool,
	err error,
) {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	ended := errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH)
	if ended {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("orphan: read stat of %d: %w", pid, err)
	}
	text := string(data)
	end := strings.LastIndex(text, statCommEnd)
	if end < 0 {
		return nil, false, fmt.Errorf("orphan: parse stat of %d: unexpected stat format", pid)
	}
	fields = strings.Fields(text[end+len(statCommEnd):])
	if len(fields) <= StartTimeField {
		return nil, false, fmt.Errorf("orphan: parse stat of %d: unexpected stat format", pid)
	}
	return fields, true, nil
}
