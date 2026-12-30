package family

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

const (
	processes   = "/proc"
	zombieState = "Z"
)

func table() (
	rows []row,
	err error,
) {
	entries, err := os.ReadDir(processes)
	if err != nil {
		return nil, fmt.Errorf("orphan: list processes: %w", err)
	}
	for _, entry := range entries {
		rows, err = appended(rows, entry.Name())
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func appended(
	rows []row,
	name string,
) (
	grown []row,
	err error,
) {
	pid := numbered(name)
	if pid == 0 {
		return rows, nil
	}
	fields, alive, err := identity.Stat(pid)
	if err != nil || !alive {
		return rows, err
	}
	parent, parentErr := strconv.Atoi(fields[identity.ParentField])
	session, sessionErr := strconv.Atoi(fields[identity.SessionField])
	if err = errors.Join(parentErr, sessionErr); err != nil {
		return nil, fmt.Errorf("orphan: parse stat of %d: %w", pid, err)
	}
	zombie := fields[identity.StateField] == zombieState
	return append(rows, row{pid: pid, parent: parent, session: session, start: fields[identity.StartTimeField], zombie: zombie}), nil
}

func numbered(
	name string,
) (
	pid int,
) {
	pid, err := strconv.Atoi(name)
	if err != nil {
		return 0
	}
	return pid
}
