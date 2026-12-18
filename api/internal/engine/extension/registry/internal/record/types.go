package record

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/release"
)

type Desired = lifecycle.Desired
type State = lifecycle.State

const (
	DesiredEnabled         = lifecycle.DesiredEnabled
	DesiredDisabled        = lifecycle.DesiredDisabled
	DesiredUninstalling    = lifecycle.DesiredUninstalling
	StateOff               = lifecycle.StateOff
	StateIdle              = lifecycle.StateIdle
	StateRunning           = lifecycle.StateRunning
	StateBackoff           = lifecycle.StateBackoff
	StateCrashed           = lifecycle.StateCrashed
	StateNeedsNewerCrowbar = lifecycle.StateNeedsNewerCrowbar
	StateQueueFailed       = lifecycle.StateQueueFailed
)

type Bundled = refusal.Bundled
type DigestMismatch = refusal.DigestMismatch
type Downgrade = refusal.Downgrade
type NeedsNewer = refusal.NeedsNewer
type Reserved = refusal.Reserved
type StillOn = refusal.StillOn

const (
	ExitBundled        = refusal.ExitBundled
	ExitDigestMismatch = refusal.ExitDigestMismatch
	ExitDowngrade      = refusal.ExitDowngrade
	ExitNeedsNewer     = refusal.ExitNeedsNewer
	ExitReserved       = refusal.ExitReserved
	ExitStillOn        = refusal.ExitStillOn
	NeedsNewerReason   = refusal.NeedsNewerReason
	ReservedID         = refusal.ReservedID
)

var (
	ErrBundled        = refusal.ErrBundled
	ErrDigestMismatch = refusal.ErrDigestMismatch
	ErrDowngrade      = refusal.ErrDowngrade
	ErrNeedsNewer     = refusal.ErrNeedsNewer
	ErrReserved       = refusal.ErrReserved
	ErrStillOn        = refusal.ErrStillOn
)

type Version = release.Version
type Release = release.Artifact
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
