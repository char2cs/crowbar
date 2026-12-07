//go:build linux

package process

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

const (
	startTimeField = 19
	statCommEnd    = ")"
)

var errStatFormat = errors.New("unexpected stat format")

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
		return "", false, fmt.Errorf("process: read stat of %d: %w", pid, err)
	}
	text := string(data)
	end := strings.LastIndex(text, statCommEnd)
	if end < 0 {
		return "", false, fmt.Errorf("process: parse stat of %d: %w", pid, errStatFormat)
	}
	fields := strings.Fields(text[end+len(statCommEnd):])
	if len(fields) <= startTimeField {
		return "", false, fmt.Errorf("process: parse stat of %d: %w", pid, errStatFormat)
	}
	return fields[startTimeField], true, nil
}
