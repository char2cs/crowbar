package workdir

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const runnerDirMode = 0o700

type RunnerTmpDirs interface {
	Create(
		dir string,
	) error

	Reap(
		ctx context.Context,
		home string,
		dir string,
	)
}

type runnerTmpDirs struct {
	mu sync.Mutex
}

func NewRunnerTmpDirs() RunnerTmpDirs {
	return &runnerTmpDirs{}
}

func (d *runnerTmpDirs) Create(
	dir string,
) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := os.MkdirAll(dir, runnerDirMode); err != nil {
		return fmt.Errorf("lifecycle: create runner dir %s: %w", dir, err)
	}
	return nil
}

func (d *runnerTmpDirs) Reap(
	ctx context.Context,
	home string,
	dir string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := removeUnderHome(home, dir); err != nil {
		slog.WarnContext(ctx, "lifecycle: reap a runner directory (best-effort)", "err", err)
		return
	}
	for _, parent := range []string{filepath.Dir(dir), filepath.Dir(filepath.Dir(dir))} {
		if !underHome(parent, home) || os.Remove(parent) != nil {
			return
		}
	}
}

func removeUnderHome(
	home string,
	target string,
) error {
	if !underHome(target, home) {
		return fmt.Errorf("refusing to remove %s: not under the crowbar home %s", target, home)
	}
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("remove %s: %w", target, err)
	}
	return nil
}

func underHome(
	path string,
	home string,
) bool {
	if path == "" || home == "" {
		return false
	}
	return strings.HasPrefix(path, strings.TrimRight(home, "/")+"/")
}
