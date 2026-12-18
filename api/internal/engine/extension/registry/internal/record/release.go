package record

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/release"

type Version = release.Version
type Release = release.Release
type Candidate = release.Candidate
type Compat = release.Compat
type Outcome = release.Outcome

const (
	CompatSupported         = release.CompatSupported
	CompatNeedsNewer        = release.CompatNeedsNewer
	OutcomeInstall          = release.OutcomeInstall
	OutcomeAlreadyInstalled = release.OutcomeAlreadyInstalled
	OutcomeUpdate           = release.OutcomeUpdate
)
