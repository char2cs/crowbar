package engine

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

const (
	psColumns   = "pid=,pgid=,command="
	psMinFields = 3
	psPIDField  = 0
	psPGIDField = 1
	psCmdField  = 2
)

func GroupMembers(
	ctx context.Context,
	pgid int,
) (
	members []Member,
	err error,
) {
	output, err := exec.CommandContext(ctx, "ps", "-axo", psColumns).Output()
	if err != nil {
		return nil, fmt.Errorf("group members %d: ps: %w", pgid, err)
	}
	for _, line := range strings.Split(string(output), "\n") {
		if member, ok := parseMember(line, pgid); ok {
			members = append(members, member)
		}
	}
	return members, nil
}

func KillGroup(
	pgid int,
) error {
	err := syscall.Kill(-pgid, syscall.SIGKILL)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("kill group %d: %w", pgid, err)
	}
	return nil
}

func parseMember(
	line string,
	pgid int,
) (
	member Member,
	ok bool,
) {
	fields := strings.Fields(line)
	if len(fields) < psMinFields {
		return Member{}, false
	}
	linePGID, pgidErr := strconv.Atoi(fields[psPGIDField])
	pid, pidErr := strconv.Atoi(fields[psPIDField])
	malformed := pgidErr != nil || pidErr != nil
	if malformed || linePGID != pgid {
		return Member{}, false
	}
	return Member{PID: pid, Command: strings.Join(fields[psCmdField:], " ")}, true
}
