package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
)

type (
	Badge = badge.Badge
)

const (
	IconWarning  = badge.IconWarning
	ToneNegative = badge.ToneNegative
	KindRepo     = listing.KindRepo
	KindWorktree = listing.KindWorktree
)
