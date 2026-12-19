package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/push"
)

type (
	Badge        = badge.Badge
	Deps         = push.Deps
	RefusedError = fault.RefusedError
	Checkout     = listing.Checkout
	Entry        = listing.Entry
	Files        = listing.Files
	Kind         = listing.Kind
)

const (
	IconWarning  = badge.IconWarning
	ToneNegative = badge.ToneNegative
	KindRepo     = listing.KindRepo
	KindWorktree = listing.KindWorktree
)
