package site

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

type siting struct {
	home  string
	dirs  runnerdep.Dirs
	paths env.Paths
}

func NewSite(
	home string,
	dirs runnerdep.Dirs,
	paths env.Paths,
) Site {
	return &siting{home: home, dirs: dirs, paths: paths}
}

func (s *siting) Resolve(
	record modelrecord.Record,
	runnerID string,
	providerID string,
) (
	site environment.Paths,
	err error,
) {
	if record.Cwd == "" {
		return environment.Paths{}, fmt.Errorf(
			"lifecycle: spawn runner: thread %s has no working directory: %w", record.ID, problem.ErrUnprocessable,
		)
	}
	if err = requireFolder(record.Cwd); err != nil {
		return environment.Paths{}, err
	}
	tmpDir := s.paths.RunnerDir(s.home, record.ID, runnerID, providerID)
	if err = s.dirs.Create(tmpDir); err != nil {
		return environment.Paths{}, fmt.Errorf("lifecycle: spawn runner: mkdir tmp: %w", err)
	}
	return environment.Paths{Home: s.home, WorkDir: CanonicalDir(record.Cwd), TmpDir: tmpDir}, nil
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

func requireFolder(
	dir string,
) error {
	_, err := os.Stat(dir + string(filepath.Separator) + ".")
	if err == nil {
		return nil
	}
	return supplier.NewNotStarted(problem.AgentNotStarted, folderRefusal(err)+dir, err)
}

func folderRefusal(
	err error,
) string {
	if errors.Is(err, fs.ErrPermission) {
		return "Crowbar doesn’t have permission to open this thread’s folder: "
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return "This thread’s folder no longer exists: "
	}
	return "Crowbar couldn’t open this thread’s folder: "
}
