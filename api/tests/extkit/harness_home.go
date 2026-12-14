package extkit

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	dirMode     = 0o700
	fileMode    = 0o600
	homeDirName = "home"
	logsDirName = "logs"
	logFileName = "engine.log"
	envHome     = "HOME"
	envPath     = "PATH"
	envPairFmt  = "%s=%s"
)

type HarnessHome struct {
	Root string
	Logs string
}

func NewHome(
	parent string,
) (
	home HarnessHome,
	err error,
) {
	home = HarnessHome{
		Root: filepath.Join(parent, homeDirName),
		Logs: filepath.Join(parent, logsDirName),
	}
	for _, dir := range []string{home.Root, home.Logs} {
		if err = os.MkdirAll(dir, dirMode); err != nil {
			return HarnessHome{}, fmt.Errorf("new home: create %s: %w", dir, err)
		}
	}
	return home, nil
}

func (h HarnessHome) LogPath() string {
	return filepath.Join(h.Logs, logFileName)
}

func (h HarnessHome) Env(
	extra map[string]string,
) (
	env []string,
) {
	pairs := map[string]string{
		envHome:     h.Root,
		home.EnvVar: h.Root,
		envPath:     os.Getenv(envPath),
	}
	maps.Copy(pairs, extra)
	for _, key := range slices.Sorted(maps.Keys(pairs)) {
		env = append(env, fmt.Sprintf(envPairFmt, key, pairs[key]))
	}
	return env
}
