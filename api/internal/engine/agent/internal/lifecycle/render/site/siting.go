package site

import (
	"fmt"
	"path/filepath"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type siting struct {
	home  string
	dirs  runnerdep.Dirs
	paths port.Paths
}

func NewSpawnSite(
	home string,
	dirs runnerdep.Dirs,
	paths port.Paths,
) SpawnSite {
	return &siting{home: home, dirs: dirs, paths: paths}
}

func (s *siting) Resolve(
	record modelrecord.Record,
	runnerID string,
	providerID string,
) (
	site spawnsite.SpawnPaths,
	err error,
) {
	if record.Cwd == "" {
		return spawnsite.SpawnPaths{}, fmt.Errorf(
			"lifecycle: spawn runner: thread %s has no working directory: %w", record.ID, problem.ErrUnprocessable,
		)
	}
	tmpDir := s.paths.RunnerDir(s.home, record.ID, runnerID, providerID)
	if err = s.dirs.Create(tmpDir); err != nil {
		return spawnsite.SpawnPaths{}, fmt.Errorf("lifecycle: spawn runner: mkdir tmp: %w", err)
	}
	return spawnsite.SpawnPaths{Home: s.home, WorkDir: CanonicalDir(record.Cwd), TmpDir: tmpDir}, nil
}

func CanonicalDir(
	dir string,
) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return dir
	}
	return resolved
}
