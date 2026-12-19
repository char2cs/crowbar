package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
)

type (
	Badge    = badge.Badge
	Checkout = listing.Checkout
	Entry    = listing.Entry
	Files    = listing.Files
	Kind     = listing.Kind
)

const (
	IconWarning  = badge.IconWarning
	ToneNegative = badge.ToneNegative
	KindRepo     = listing.KindRepo
	KindWorktree = listing.KindWorktree
)
