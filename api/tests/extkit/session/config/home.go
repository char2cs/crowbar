package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

const (
	DirMode     = 0o700
	FileMode    = 0o600
	homeDirName = "home"
	logsDirName = "logs"
	logFileName = "engine.log"
	envHome     = "HOME"
	envPath     = "PATH"
	envPairFmt  = "%s=%s"
)

var ErrNoHomeEnv = errors.New("extkit: no home environment variable name supplied")

type Home struct {
	Root    string
	Logs    string
	HomeEnv string
}

func NewHome(
	parent string,
	homeEnv string,
) (
	homeDir Home,
	err error,
) {
	if homeEnv == "" {
		return Home{}, fmt.Errorf("new home: %w", ErrNoHomeEnv)
	}
	homeDir = Home{
		HomeEnv: homeEnv,
		Root:    filepath.Join(parent, homeDirName),
		Logs:    filepath.Join(parent, logsDirName),
	}
	for _, dir := range []string{homeDir.Root, homeDir.Logs} {
		if err = os.MkdirAll(dir, DirMode); err != nil {
			return Home{}, fmt.Errorf("new home: create %s: %w", dir, err)
		}
	}
	return homeDir, nil
}

func (h Home) LogPath() string {
	return filepath.Join(h.Logs, logFileName)
}

func (h Home) Env(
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
