package variant

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	EnvMode      = "CROWBAR_FLOWS_MODE"
	EnvShard     = "CROWBAR_FLOWS_SHARD"
	EnvRepeat    = "CROWBAR_FLOWS_REPEAT"
	EnvWorkers   = "CROWBAR_FLOWS_WORKERS"
	EnvJUnit     = "CROWBAR_FLOWS_JUNIT"
	EnvArtifacts = "CROWBAR_FLOWS_ARTIFACTS"
	EnvAPI       = "CROWBAR_FLOWS_API"
	EnvIDs       = "CROWBAR_FLOWS_IDS"
	EnvTags      = "CROWBAR_FLOWS_TAGS"
	EnvSmoke     = "CROWBAR_FLOWS_SMOKE"
	EnvDeadline  = "CROWBAR_FLOWS_DEADLINE"

	defaultWorkers = 4
)

var ErrInvalidSetting = errors.New("variant: invalid setting")

type Settings struct {
	Mode      Mode
	Shard     Shard
	Repeat    int
	Workers   int
	Version   daemon.APIVersion
	JUnit     string
	Artifacts string
	IDs       []scenario.ID
	Tags      []scenario.Tag
	Smoke     []scenario.ID
	Deadline  time.Duration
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
		Version:   daemon.V0,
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
	if err = settings.parseSelection(lookup); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func (s *Settings) parseSelection(
	lookup func(string) string,
) (
	err error,
) {
	if s.IDs, err = parseIDs(EnvIDs, lookup(EnvIDs), nil); err != nil {
		return err
	}
	if s.Tags, err = parseTags(EnvTags, lookup(EnvTags)); err != nil {
		return err
	}
	if s.Smoke, err = parseIDs(EnvSmoke, lookup(EnvSmoke), defaultSmoke()); err != nil {
		return err
	}
	s.Deadline, err = deadlineOrDefault(lookup(EnvDeadline), s.Mode.Deadline())
	return err
}

func deadlineOrDefault(
	text string,
	fallback time.Duration,
) (
	deadline time.Duration,
	err error,
) {
	if text == "" {
		return fallback, nil
	}
	deadline, err = time.ParseDuration(text)
	if err != nil || deadline <= 0 {
		return 0, fmt.Errorf("setting %s: %q: %w", EnvDeadline, text, ErrInvalidSetting)
	}
	return deadline, nil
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
	daemon.APIVersion,
	error,
) {
	version := daemon.APIVersion(text)
	switch version {
	case "":
		return daemon.V0, nil
	case daemon.V0, daemon.V1:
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
