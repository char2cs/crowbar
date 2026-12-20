package status

import (
	"github.com/char2cs/crowbar/extensions/git/internal/status/internal/porcelain"
)

type (
	Entry = porcelain.Entry
)

const (
	KindModified  = porcelain.KindModified
	KindUntracked = porcelain.KindUntracked
)
