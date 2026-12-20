package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

type (
	Kind = lineage.Kind
)

const (
	KindRepo        = lineage.KindRepo
	KindWorktree    = lineage.KindWorktree
	KindPlaceholder = lineage.KindPlaceholder
	PhaseReady      = spec.PhaseReady
	PhaseBusy       = spec.PhaseBusy
	PhaseFailed     = spec.PhaseFailed
	RetryKind       = trial.RetryKind
)
