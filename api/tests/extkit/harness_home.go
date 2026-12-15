package extkit

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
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
	Root    string
	Logs    string
	HomeEnv string
}

func NewHome(
	parent string,
	homeEnv string,
) (
	home HarnessHome,
	err error,
) {
	if homeEnv == "" {
		return HarnessHome{}, fmt.Errorf("new home: %w", ErrNoHomeEnv)
	}
	home = HarnessHome{
		HomeEnv: homeEnv,
		Root:    filepath.Join(parent, homeDirName),
		Logs:    filepath.Join(parent, logsDirName),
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
		envHome:   h.Root,
		h.HomeEnv: h.Root,
		envPath:   os.Getenv(envPath),
	}
	maps.Copy(pairs, extra)
	for _, key := range slices.Sorted(maps.Keys(pairs)) {
		env = append(env, fmt.Sprintf(envPairFmt, key, pairs[key]))
	}
	return env
}
