package safemode

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

type Boot struct {
	root       *os.Root
	now        func() time.Time
	extensions Disabler
}

func NewBoot(
	root *os.Root,
	now func() time.Time,
	extensions Disabler,
) *Boot {
	return &Boot{root: root, now: now, extensions: extensions}
}

func (s *Boot) Boot(
	ctx context.Context,
) (
	blamed []domain.ExtensionID,
	err error,
) {
	log := NewExitLog(s.root)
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

func (s *Boot) recordPreviousExit(
	log ExitLog,
) error {
	marker, err := inflight.ReadMarker(s.root)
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
	return log.Append(Exit{At: s.now(), Blamed: Blame(marker, crash)})
}

func (s *Boot) startRun() error {
	if err := StartCrashOutput(s.root); err != nil {
		return err
	}
	return inflight.WriteMarker(s.root, inflight.Marker{})
}

type Disabler interface {
	DisableAll(ctx context.Context) error
}
