package process

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	statusPathFmt = "/proc/%d/status"
	residentKey   = "VmRSS:"
	kibibyte      = 1 << 10
)

var errNoResident = errors.New("budget: the process reports no resident size")

func residentBytes(
	pid int,
) (
	bytes int64,
	err error,
) {
	written, err := os.ReadFile(fmt.Sprintf(statusPathFmt, pid))
	if err != nil {
		return 0, fmt.Errorf("resident size: %w", err)
	}
	_, after, found := strings.Cut(string(written), residentKey)
	fields := strings.Fields(after)
	missing := !found || len(fields) == 0
	if missing {
		return 0, fmt.Errorf("resident size of %d: %w", pid, errNoResident)
	}
	kib, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("resident size of %d: %w", pid, err)
	}
	return kib * kibibyte, nil
}
