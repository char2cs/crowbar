package safemode

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

type startupBooter struct {
	root       *os.Root
	now        func() time.Time
	disableAll func(ctx context.Context) error
	logger     *slog.Logger
}

func NewBooter(
	root *os.Root,
	now func() time.Time,
	disableAll func(ctx context.Context) error,
	logger *slog.Logger,
) Booter {
	return &startupBooter{root: root, now: now, disableAll: disableAll, logger: logger}
}

func (s *startupBooter) Boot(
	ctx context.Context,
) (
	blamed []extension.ID,
	err error,
) {
	log := NewExitLog(s.root)
	if err := s.recordPreviousExit(ctx, log); err != nil {
		return nil, err
	}
	if err := s.startRun(ctx); err != nil {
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
	if err := s.unlessRefused(ctx, ExitsFile, log.Clear()); err != nil {
		return nil, err
	}
	return blamed, nil
}

func (s *startupBooter) recordPreviousExit(
	ctx context.Context,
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
	return s.unlessRefused(ctx, ExitsFile, log.Append(Exit{At: s.now(), Blamed: Blame(marker, crash)}))
}

func (s *startupBooter) startRun(
	ctx context.Context,
) error {
	if err := s.unlessRefused(ctx, CrashOutputFile, StartCrashOutput(s.root)); err != nil {
		return err
	}
	return s.unlessRefused(ctx, inflight.File, inflight.WriteMarker(s.root, inflight.Marker{}))
}

func (s *startupBooter) unlessRefused(
	ctx context.Context,
	file string,
	err error,
) error {
	if !archive.WriteFailed(err) {
		return err
	}
	s.logger.WarnContext(ctx, "safe mode: run file not written", "file", file, "error", err)
	return nil
}
