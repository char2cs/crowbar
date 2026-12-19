package containment

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type SafemodeBoot struct {
	root       *os.Root
	now        func() time.Time
	extensions SafemodeDisabler
}

func NewSafemodeBoot(
	root *os.Root,
	now func() time.Time,
	extensions SafemodeDisabler,
) *SafemodeBoot {
	return &SafemodeBoot{root: root, now: now, extensions: extensions}
}

func (s *SafemodeBoot) Boot(
	ctx context.Context,
) (
	blamed []extension.ID,
	err error,
) {
	log := NewSafemodeExitLog(s.root)
	if err := s.recordPreviousExit(log); err != nil {
		return nil, err
	}
	if err := s.startRun(); err != nil {
		return nil, err
	}
	exits, err := log.Recent(s.now())
	if err != nil {
		return nil, err
	}
	blamed = Decide(exits)
	if len(blamed) == 0 {
		return nil, nil
	}
	if err := s.extensions.DisableAll(ctx); err != nil {
		return nil, fmt.Errorf("safe mode: disable extensions: %w", err)
	}
	if err := log.Clear(); err != nil {
		return nil, err
	}
	return blamed, nil
}

func (s *SafemodeBoot) recordPreviousExit(
	log SafemodeExitLog,
) error {
	marker, err := ReadInflightMarker(s.root)
	if err != nil {
		return err
	}
	if marker.Clean {
		return nil
	}
	crash, err := s.root.ReadFile(CrashOutputFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read crash output: %w", err)
	}
	return log.Append(SafemodeExit{At: s.now(), Blamed: Blame(marker, crash)})
}

func (s *SafemodeBoot) startRun() error {
	if err := StartCrashOutput(s.root); err != nil {
		return err
	}
	return WriteInflightMarker(s.root, InflightMarker{})
}
