package engine

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

const (
	EnvReapTag = "CROWBAR_FLOWS_REAP_TAG"

	psEnvColumns = "pid=,command="
	psEnvFlags   = "-axewwo"
)

func NewReapTag() string {
	return rand.Text()
}

func KillTagged(
	ctx context.Context,
	tag string,
) error {
	output, err := exec.CommandContext(ctx, "ps", psEnvFlags, psEnvColumns).Output()
	if err != nil {
		return fmt.Errorf("kill tagged: ps: %w", err)
	}
	marker := " " + EnvReapTag + "=" + tag
	var errs []error
	for _, line := range strings.Split(string(output), "\n") {
		if pid, ok := taggedPID(line, marker); ok {
			errs = append(errs, killPID(pid))
		}
	}
	return errors.Join(errs...)
}

func taggedPID(
	line string,
	marker string,
) (
	pid int,
	ok bool,
) {
	fields := strings.Fields(line)
	carriesMarker := strings.Contains(line, marker+" ") || strings.HasSuffix(line, marker)
	if len(fields) == 0 || !carriesMarker {
		return 0, false
	}
	pid, err := strconv.Atoi(fields[0])
	return pid, err == nil && pid != os.Getpid()
}

func killPID(
	pid int,
) error {
	err := syscall.Kill(pid, syscall.SIGKILL)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("kill tagged %d: %w", pid, err)
	}
	return nil
}
