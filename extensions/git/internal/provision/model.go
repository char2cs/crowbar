package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/style"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

type (
	Kind       = lineage.Kind
	Owner      = lineage.Owner
	Parent     = lineage.Parent
	Spec       = spec.Spec
	State      = spec.State
	Phase      = spec.Phase
	Style      = style.Style
	Font       = style.Font
	TitleFrom  = style.TitleFrom
	RetryState = trial.RetryState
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
