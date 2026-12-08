package containment

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"
)

const (
	ExitsFile          = "exits"
	SafemodeExitWindow = 30 * time.Minute
)

type SafemodeExitLog struct {
	root *os.Root
}

func NewSafemodeExitLog(
	root *os.Root,
) SafemodeExitLog {
	return SafemodeExitLog{root: root}
}

func (l SafemodeExitLog) Recent(
	now time.Time,
) (
	exits []SafemodeExit,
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

func (l SafemodeExitLog) Append(
	exit SafemodeExit,
) error {
	kept, err := l.Recent(exit.At)
	if err != nil {
		return err
	}
	return l.write(append(kept, exit))
}

func (l SafemodeExitLog) Clear() error {
	return l.write(nil)
}

func (l SafemodeExitLog) write(
	exits []SafemodeExit,
) error {
	var out strings.Builder
	for _, exit := range exits {
		out.WriteString(exit.format() + "\n")
	}
	return writeAtomic(l.root, ExitsFile, []byte(out.String()))
}
