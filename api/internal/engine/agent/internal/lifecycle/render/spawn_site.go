package render

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnSite interface {
	Resolve(
		record thread.Record,
		runnerID string,
		providerID string,
	) (
		site SpawnPaths,
		err error,
	)
}

type spawnSite struct {
	home  string
	dirs  runner.Dirs
	paths port.Paths
}

func NewSpawnSite(
	home string,
	dirs runner.Dirs,
	paths port.Paths,
) SpawnSite {
	return &spawnSite{home: home, dirs: dirs, paths: paths}
}

func (s *spawnSite) Resolve(
	record thread.Record,
	runnerID string,
	providerID string,
) (
	site SpawnPaths,
	err error,
) {
	if record.Cwd == "" {
		return SpawnPaths{}, fmt.Errorf(
			"lifecycle: spawn runner: thread %s has no working directory: %w", record.ID, model.ErrProblemUnprocessable,
		)
	}
	tmpDir := s.paths.RunnerDir(s.home, record.ID, runnerID, providerID)
	if err = s.dirs.Create(tmpDir); err != nil {
		return SpawnPaths{}, fmt.Errorf("lifecycle: spawn runner: mkdir tmp: %w", err)
	}
	return SpawnPaths{Home: s.home, WorkDir: canonicalDir(record.Cwd), TmpDir: tmpDir}, nil
}

func canonicalDir(
	dir string,
) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return dir
	}
	return resolved
}
