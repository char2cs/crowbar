package record

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"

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
