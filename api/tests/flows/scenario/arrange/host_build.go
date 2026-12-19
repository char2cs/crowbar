package arrange

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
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
	return fmt.Errorf("validate host build: %q, allowed %s: %w", string(b), condition.JoinNames(hostBuilds()), ErrUnknownBuild)
}
