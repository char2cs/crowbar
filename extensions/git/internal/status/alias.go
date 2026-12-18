package status

import (
	"github.com/char2cs/crowbar/extensions/git/internal/status/internal/porcelain"
)

type (
	Entry     = porcelain.Entry
	ForkPoint = porcelain.ForkPoint
	Kind      = porcelain.Kind
	Snapshot  = porcelain.Snapshot
)

const (
	KindModified  = porcelain.KindModified
	KindUntracked = porcelain.KindUntracked
)
