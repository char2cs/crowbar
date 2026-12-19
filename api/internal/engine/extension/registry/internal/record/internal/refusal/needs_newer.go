package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	ExitNeedsNewer   = 13
	NeedsNewerReason = manifest.NeedsNewerReason
)

var ErrNeedsNewer = manifest.ErrNeedsNewer

type NeedsNewer struct {
	ID extension.ID
}

func (e NeedsNewer) Error() string { return ErrNeedsNewer.Error() + ": " + e.ID.String() }

func (e NeedsNewer) Unwrap() error { return ErrNeedsNewer }

func (e NeedsNewer) Exit() int { return ExitNeedsNewer }
