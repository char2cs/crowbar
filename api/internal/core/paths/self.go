package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const deletedSuffix = " (deleted)"

func SelfExecutable() (
	string,
	error,
) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("paths: own executable: %w", err)
	}
	return liveExecutable(exe, os.Getpid()), nil
}

func liveExecutable(
	exe string,
	pid int,
) string {
	trimmed := strings.TrimSuffix(exe, deletedSuffix)
	resolved, err := filepath.EvalSymlinks(trimmed)
	if err == nil {
		return resolved
	}
	if runtime.GOOS == "linux" {
		return fmt.Sprintf("/proc/%d/exe", pid)
	}
	return trimmed
}
