package safemode

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

const (
	ExitsFile          = "exits"
	SafemodeExitWindow = 30 * time.Minute
)

type ExitLog struct {
	root *os.Root
}

func NewExitLog(
	root *os.Root,
) ExitLog {
	return ExitLog{root: root}
}

func (l ExitLog) Recent(
	now time.Time,
) (
	exits []Exit,
	err error,
) {
	data, err := l.root.ReadFile(ExitsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read exits: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		exit, ok := parseSafemodeExit(line)
		if ok && now.Sub(exit.At) < SafemodeExitWindow {
			exits = append(exits, exit)
		}
	}
	return exits, nil
}

func (l ExitLog) Append(
	exit Exit,
) error {
	kept, err := l.Recent(exit.At)
	if err != nil {
		return err
	}
	return l.write(append(kept, exit))
}

func (l ExitLog) Clear() error {
	return l.write(nil)
}

func (l ExitLog) write(
	exits []Exit,
) error {
	var out strings.Builder
	for _, exit := range exits {
		out.WriteString(exit.format() + "\n")
	}
	return inflight.WriteAtomic(l.root, ExitsFile, []byte(out.String()))
}
