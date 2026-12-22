package world

import (
	"errors"
	"fmt"

	kitsubject "github.com/char2cs/crowbar/api/tests/extkit/subject"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const (
	EnvGate            = "CROWBAR_KILLWRITE_GATE"
	EnvPackage         = "CROWBAR_KILLWRITE_PACKAGE"
	EnvUpdate          = "CROWBAR_KILLWRITE_UPDATE"
	EnvMigrate         = "CROWBAR_KILLWRITE_MIGRATE"
	EnvBranchOutScript = "CROWBAR_KILLWRITE_BRANCH_OUT_SCRIPT"
)

var ErrNotConfigured = errors.New("killwrite: environment variable not set")

type Config struct {
	Binary          daemon.Binary
	Subject         kitsubject.Subject
	Update          kitsubject.Subject
	Migrate         kitsubject.Subject
	BranchOutScript string
}

func ConfigFromEnv(
	lookup func(string) string,
) (
	config Config,
	err error,
) {
	if config.Binary, err = daemon.LocateBinary(lookup); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if config.BranchOutScript = lookup(EnvBranchOutScript); config.BranchOutScript == "" {
		return Config{}, fmt.Errorf("config: %s: %w", EnvBranchOutScript, ErrNotConfigured)
	}
	targets := []struct {
		env     string
		subject *kitsubject.Subject
	}{
		{EnvPackage, &config.Subject},
		{EnvUpdate, &config.Update},
		{EnvMigrate, &config.Migrate},
	}
	for _, target := range targets {
		if *target.subject, err = loadSubject(lookup, target.env); err != nil {
			return Config{}, fmt.Errorf("config: %w", err)
		}
	}
	return config, nil
}

func loadSubject(
	lookup func(string) string,
	env string,
) (
	subject kitsubject.Subject,
	err error,
) {
	path := lookup(env)
	if path == "" {
		return kitsubject.Subject{}, fmt.Errorf("%s: %w", env, ErrNotConfigured)
	}
	return kitsubject.LoadSubject(path)
}
