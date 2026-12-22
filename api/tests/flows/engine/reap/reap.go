package reap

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

	PsEnvColumns = "pid=,command="
	PsEnvFlags   = "-axewwo"
)

func NewReapTag() string {
	return rand.Text()
}

func KillTagged(
	ctx context.Context,
	tag string,
) error {
	members, err := Tagged(ctx, tag)
	if err != nil {
		return fmt.Errorf("kill tagged: %w", err)
	}
	var errs []error
	for _, member := range members {
		errs = append(errs, killPID(member.PID))
	}
	return errors.Join(errs...)
}

func Tagged(
	ctx context.Context,
	tag string,
) (
	members []Member,
	err error,
) {
	output, err := exec.CommandContext(ctx, psBinary, PsEnvFlags, PsEnvColumns).Output()
	if err != nil {
		return nil, fmt.Errorf("tagged members: ps: %w", err)
	}
	marker := " " + EnvReapTag + "=" + tag
	for _, line := range strings.Split(string(output), "\n") {
		if pid, ok := TaggedPID(line, marker); ok {
			members = append(members, Member{PID: pid, Command: strings.Fields(line)[1]})
		}
	}
	return members, nil
}

func TaggedPID(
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
