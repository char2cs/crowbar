package variant

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	EnvMode      = "CROWBAR_FLOWS_MODE"
	EnvShard     = "CROWBAR_FLOWS_SHARD"
	EnvRepeat    = "CROWBAR_FLOWS_REPEAT"
	EnvWorkers   = "CROWBAR_FLOWS_WORKERS"
	EnvJUnit     = "CROWBAR_FLOWS_JUNIT"
	EnvArtifacts = "CROWBAR_FLOWS_ARTIFACTS"
	EnvAPI       = "CROWBAR_FLOWS_API"

	defaultWorkers = 4
)

var ErrInvalidSetting = errors.New("variant: invalid setting")

type Settings struct {
	Mode      Mode
	Shard     Shard
	Repeat    int
	Workers   int
	Version   engine.APIVersion
	JUnit     string
	Artifacts string
}

func SettingsFromEnv(
	lookup func(string) string,
) (
	settings Settings,
	err error,
) {
	settings = Settings{
		Repeat:    1,
		Workers:   defaultWorkers,
		Version:   engine.V0,
		JUnit:     lookup(EnvJUnit),
		Artifacts: lookup(EnvArtifacts),
	}
	if settings.Mode, err = modeOrDefault(lookup(EnvMode)); err != nil {
		return Settings{}, err
	}
	if settings.Shard, err = ParseShard(lookup(EnvShard)); err != nil {
		return Settings{}, err
	}
	if settings.Repeat, err = positive(EnvRepeat, lookup(EnvRepeat), settings.Repeat); err != nil {
		return Settings{}, err
	}
	if settings.Workers, err = positive(EnvWorkers, lookup(EnvWorkers), settings.Workers); err != nil {
		return Settings{}, err
	}
	if settings.Version, err = versionOrDefault(lookup(EnvAPI)); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func modeOrDefault(
	text string,
) (
	Mode,
	error,
) {
	if text == "" {
		return ModePullRequest, nil
	}
	return ParseMode(text)
}

func versionOrDefault(
	text string,
) (
	engine.APIVersion,
	error,
) {
	version := engine.APIVersion(text)
	switch version {
	case "":
		return engine.V0, nil
	case engine.V0, engine.V1:
		return version, nil
	default:
		return "", fmt.Errorf("setting %s: %q: %w", EnvAPI, text, ErrInvalidSetting)
	}
}

func positive(
	name string,
	text string,
	fallback int,
) (
	value int,
	err error,
) {
	if text == "" {
		return fallback, nil
	}
	value, err = strconv.Atoi(text)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("setting %s: %q: %w", name, text, ErrInvalidSetting)
	}
	return value, nil
}
