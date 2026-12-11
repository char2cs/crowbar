package scenario

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUnknownBuild = errors.New("scenario: unknown host build")

type HostBuild string

const (
	BuildDevelopDev     HostBuild = "develop-dev"
	BuildDevelopRelease HostBuild = "develop-release"
)

func hostBuilds() []HostBuild {
	return []HostBuild{BuildDevelopDev, BuildDevelopRelease}
}

func (b HostBuild) Validate() error {
	if slices.Contains(hostBuilds(), b) {
		return nil
	}
	return fmt.Errorf("validate host build: %q, allowed %s: %w", string(b), joinNames(hostBuilds()), ErrUnknownBuild)
}
