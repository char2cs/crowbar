package safemode

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

type Booter interface {
	Boot(
		ctx context.Context,
	) (
		blamed []extension.ID,
		err error,
	)
}

type booter struct {
	root       *os.Root
	now        func() time.Time
	disableAll func(ctx context.Context) error
}

func NewBooter(
	root *os.Root,
	now func() time.Time,
	disableAll func(ctx context.Context) error,
) Booter {
	return &booter{root: root, now: now, disableAll: disableAll}
}

func (s *booter) Boot(
	ctx context.Context,
) (
	blamed []extension.ID,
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
	if err := s.disableAll(ctx); err != nil {
		return nil, fmt.Errorf("safe mode: disable extensions: %w", err)
	}
	if err := log.Clear(); err != nil {
		return nil, err
	}
	return blamed, nil
}

func (s *booter) recordPreviousExit(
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

func (s *booter) startRun() error {
	if err := StartCrashOutput(s.root); err != nil {
		return err
	}
	return inflight.WriteMarker(s.root, inflight.Marker{})
}
